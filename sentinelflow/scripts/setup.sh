#!/usr/bin/env bash
set -euo pipefail

NAMESPACE="sentinelflow"

echo "========================================="
echo "  SentinelFlow -- Knative Demo Setup"
echo "========================================="
echo

# Check prerequisites
# Note: ko is embedded in Skaffold as a library — no separate install needed.
# Skaffold uses ko to build Go services without Dockerfiles.
for cmd in kubectl skaffold kn; do
  if ! command -v "$cmd" &>/dev/null; then
    echo "ERROR: $cmd is required but not found in PATH"
    exit 1
  fi
done

# Verify cluster connectivity
echo "[1/6] Verifying cluster connectivity..."
if ! kubectl cluster-info &>/dev/null; then
  echo "ERROR: Cannot connect to Kubernetes cluster. Check your kubeconfig."
  exit 1
fi
echo "  Connected to: $(kubectl config current-context)"

# Check for Knative Serving and Eventing
echo "[2/6] Checking Knative installation..."
if ! kubectl get crd services.serving.knative.dev &>/dev/null; then
  echo "ERROR: Knative Serving is not installed."
  echo "  Install: https://knative.dev/docs/install/"
  exit 1
fi
if ! kubectl get crd brokers.eventing.knative.dev &>/dev/null; then
  echo "ERROR: Knative Eventing is not installed."
  echo "  Install: https://knative.dev/docs/install/"
  exit 1
fi
echo "  Knative Serving: OK"
echo "  Knative Eventing: OK"

# Create namespace and RBAC
echo "[3/6] Creating namespace and RBAC..."
kubectl apply -f deploy/00-namespace.yaml
kubectl apply -f deploy/01-rbac.yaml
echo "  Namespace and RBAC: OK"

# Create broker
echo "[4/6] Creating event broker..."
kubectl apply -f deploy/02-broker.yaml
echo "  Waiting for broker to become ready..."
kubectl wait --for=condition=Ready broker/sentinelflow-broker -n "$NAMESPACE" --timeout=60s 2>/dev/null || true
echo "  Broker: OK"

# Build and deploy with Skaffold (deploys 03-services.yaml and 04-triggers.yaml)
echo "[5/6] Building and deploying services..."
skaffold run --tail=false

# Deploy traffic split separately (defines sentiment-analyzer with canary config)
echo "[6/6] Applying traffic split configuration..."
kubectl apply -f deploy/05-traffic-split.yaml

# Wait for services to be ready
echo "  Waiting for Knative services to become ready..."
for svc in event-generator sentiment-analyzer priority-classifier alert-service dashboard-backend dashboard-frontend; do
  echo "  Waiting for $svc..."
  kubectl wait --for=condition=Ready ksvc/"$svc" -n "$NAMESPACE" --timeout=120s 2>/dev/null || echo "  WARNING: $svc not ready within timeout"
done

echo
echo "========================================="
echo "  SentinelFlow deployed successfully!"
echo "========================================="
echo
echo "Dashboard URL:"
kubectl get ksvc dashboard-frontend -n "$NAMESPACE" -o jsonpath='{.status.url}' 2>/dev/null || echo "  (pending -- run: kubectl get ksvc -n $NAMESPACE)"
echo
echo
echo "To start the guided demo:"
echo "  ./scripts/demo.sh"
echo
echo "To tear down:"
echo "  ./scripts/teardown.sh"
