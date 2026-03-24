package watcher

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	k8stypes "k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/informers"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/clientcmd"
)

// PodCounts holds ready and total counts for a service's pods.
type PodCounts struct {
	Ready int `json:"ready"`
	Total int `json:"total"`
}

// podState tracks the service name and readiness of a single pod.
type podState struct {
	serviceName string
	ready       bool
}

// Broadcaster is the interface for sending pod updates. This avoids a circular
// dependency on the handlers package.
type Broadcaster interface {
	BroadcastJSON(v interface{})
}

// PodWatcher watches Knative service pods and reports status changes.
type PodWatcher struct {
	clientset *kubernetes.Clientset
	namespace string
	hub       Broadcaster
	mu        sync.Mutex

	// pods tracks every known pod by UID, storing its service name and readiness.
	pods map[k8stypes.UID]*podState

	// Debounce rapid pod events to avoid broadcast storms.
	debounceMu    sync.Mutex
	debounceTimer *time.Timer
}

// NewPodWatcher creates a PodWatcher for the given namespace.
func NewPodWatcher(namespace string, hub Broadcaster) (*PodWatcher, error) {
	config, err := rest.InClusterConfig()
	if err != nil {
		// Fall back to KUBECONFIG.
		kubeconfig := os.Getenv("KUBECONFIG")
		if kubeconfig == "" {
			home, err := os.UserHomeDir()
			if err != nil {
				return nil, fmt.Errorf("failed to get home directory: %w", err)
			}
			kubeconfig = filepath.Join(home, ".kube", "config")
		}
		config, err = clientcmd.BuildConfigFromFlags("", kubeconfig)
		if err != nil {
			return nil, fmt.Errorf("failed to build kubeconfig: %w", err)
		}
	}

	clientset, err := kubernetes.NewForConfig(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create kubernetes clientset: %w", err)
	}

	return &PodWatcher{
		clientset: clientset,
		namespace: namespace,
		hub:       hub,
		pods:      make(map[k8stypes.UID]*podState),
	}, nil
}

// Start begins watching pods and blocks until the context is cancelled.
func (pw *PodWatcher) Start(ctx context.Context) {
	log.Printf("Starting pod watcher for namespace %s", pw.namespace)

	// Create a shared informer factory scoped to the namespace.
	// Use a label selector to only watch pods that belong to a Knative service.
	// The "serving.knative.dev/service" label is set by Knative on all pods it manages.
	factory := informers.NewSharedInformerFactoryWithOptions(
		pw.clientset,
		0, // No resync period; rely on watch events.
		informers.WithNamespace(pw.namespace),
		informers.WithTweakListOptions(func(opts *metav1.ListOptions) {
			opts.LabelSelector = "serving.knative.dev/service"
		}),
	)

	podInformer := factory.Core().V1().Pods().Informer()

	podInformer.AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: func(obj interface{}) {
			pw.onPodAdd(obj)
		},
		UpdateFunc: func(oldObj, newObj interface{}) {
			pw.onPodUpdate(newObj)
		},
		DeleteFunc: func(obj interface{}) {
			pw.onPodDelete(obj)
		},
	})

	// Start the informer and block until context is done.
	factory.Start(ctx.Done())
	factory.WaitForCacheSync(ctx.Done())

	log.Println("Pod watcher cache synced, watching for changes...")

	// Block until context cancellation.
	<-ctx.Done()
	log.Println("Pod watcher stopped")
}

// extractPod extracts a *corev1.Pod from an informer callback object,
// handling the DeletedFinalStateUnknown tombstone wrapper.
func extractPod(obj interface{}) *corev1.Pod {
	pod, ok := obj.(*corev1.Pod)
	if ok {
		return pod
	}
	// Handle DeletedFinalStateUnknown.
	tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
	if !ok {
		return nil
	}
	pod, ok = tombstone.Obj.(*corev1.Pod)
	if !ok {
		return nil
	}
	return pod
}

// onPodAdd is called when a pod is first seen by the informer.
func (pw *PodWatcher) onPodAdd(obj interface{}) {
	pod := extractPod(obj)
	if pod == nil {
		return
	}

	serviceName, exists := pod.Labels["serving.knative.dev/service"]
	if !exists || serviceName == "" {
		return
	}

	pw.mu.Lock()
	pw.pods[pod.UID] = &podState{
		serviceName: serviceName,
		ready:       isPodReady(pod),
	}
	pw.mu.Unlock()

	pw.debounceBroadcast()
}

// onPodUpdate is called when a pod's state changes.
func (pw *PodWatcher) onPodUpdate(obj interface{}) {
	pod := extractPod(obj)
	if pod == nil {
		return
	}

	serviceName, exists := pod.Labels["serving.knative.dev/service"]
	if !exists || serviceName == "" {
		return
	}

	pw.mu.Lock()
	pw.pods[pod.UID] = &podState{
		serviceName: serviceName,
		ready:       isPodReady(pod),
	}
	pw.mu.Unlock()

	pw.debounceBroadcast()
}

// onPodDelete is called when a pod is removed. This properly decrements
// the pod count for the service.
func (pw *PodWatcher) onPodDelete(obj interface{}) {
	pod := extractPod(obj)
	if pod == nil {
		return
	}

	pw.mu.Lock()
	delete(pw.pods, pod.UID)
	pw.mu.Unlock()

	pw.debounceBroadcast()
}

// debounceBroadcast schedules a broadcastCounts call after a short delay,
// coalescing rapid pod events to avoid broadcast storms.
func (pw *PodWatcher) debounceBroadcast() {
	pw.debounceMu.Lock()
	defer pw.debounceMu.Unlock()
	if pw.debounceTimer != nil {
		pw.debounceTimer.Stop()
	}
	pw.debounceTimer = time.AfterFunc(200*time.Millisecond, func() {
		pw.broadcastCounts()
	})
}

// broadcastCounts rebuilds the per-service pod counts from the tracked pods
// and broadcasts the result. Acquires pw.mu internally; do not call with
// pw.mu held.
func (pw *PodWatcher) broadcastCounts() {
	pw.mu.Lock()
	counts := make(map[string]PodCounts)
	for _, ps := range pw.pods {
		c := counts[ps.serviceName]
		c.Total++
		if ps.ready {
			c.Ready++
		}
		counts[ps.serviceName] = c
	}
	pw.mu.Unlock() // Release lock BEFORE broadcast

	update := map[string]interface{}{
		"type":     "pod_update",
		"services": counts,
	}

	pw.hub.BroadcastJSON(update)
}

// isPodReady returns true if the pod has the Ready condition set to True.
func isPodReady(pod *corev1.Pod) bool {
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady {
			return condition.Status == corev1.ConditionTrue
		}
	}
	return false
}
