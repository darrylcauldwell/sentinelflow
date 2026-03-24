# From Unikernels to Minimal Containers: Building the Leanest Knative Services

Modern cloud-native platforms promise efficient, scalable workloads — but the container images running those workloads often ship megabytes of unused operating system. Unikernels have long promised a solution: compile your application directly against the kernel interface, strip everything else, and boot in milliseconds. But can you actually use unikernels with Kubernetes and Knative today?

This post explores what's viable, what isn't, and how we minimized container images for SentinelFlow — a Knative event-driven pipeline — using ko and modern Go build techniques.

## SentinelFlow: An Event-Driven Reference Architecture

Before diving into container optimisation, it helps to understand what we're optimising. SentinelFlow is a Knative event-driven pipeline that processes simulated customer interactions through sentiment analysis, priority classification, and alerting — demonstrating four cloud-native patterns: scale-to-zero, event fan-out, canary deployments, and automatic autoscaling.

### The Event Pipeline

Everything starts with the **Event Generator**, a Knative Service that produces CloudEvents of type `com.sentinelflow.interaction` — each representing a customer message arriving via email, chat, phone, or social media. The generator's rate is adjustable at runtime (0–1000 events/second) via an HTTP endpoint, allowing live demos of autoscaling behaviour.

Events are published to a **Knative Eventing Broker** (`sentinelflow-broker`), which acts as the central message hub. The broker decouples producers from consumers: the event generator doesn't know or care which services consume its events.

From the broker, **Triggers** fan each interaction event out to two independent processors simultaneously:

![SentinelFlow Event Pipeline](docs/diagrams/sentinelflow-event-pipeline.drawio.svg)

The **Sentiment Analyzer** classifies each message as positive, negative, or neutral with a confidence score. Two versions exist as separate Knative revisions: v1 uses simple keyword counting, while v2 adds weighted phrase-pattern matching (e.g., "not good" scores differently from just "good") and produces a normalised score via `tanh`. Traffic between v1 and v2 is controlled by Knative's revision-level traffic splitting — the basis for safe canary deployments.

The **Priority Classifier** independently evaluates the same interaction, assigning critical, high, medium, or low priority based on keyword matches (e.g., "outage" or "security breach" triggers critical). Its results feed the **Alert Service**, which generates escalation alerts for high-priority and immediate alerts for critical-priority interactions. Medium and low priority events pass through silently.

All results — sentiment scores, priority classifications, and alerts — flow back through the broker to the **Dashboard Backend**, which aggregates them and pushes real-time updates to connected browser clients via WebSocket.

### The Dashboard

The **Dashboard Backend** is more than a simple relay. It runs three concurrent subsystems:

- A **WebSocket Hub** managing browser connections with broadcast to all clients
- A **Metrics Aggregator** computing throughput and latency over a 10-second sliding window, broadcasting stats every second
- A **Pod Watcher** using the Kubernetes informer API to track pod lifecycle events across all Knative services, reporting ready/total counts in real time

The **Dashboard Frontend** is a React SPA with a canvas-based event flow visualisation showing coloured particles (green/red/amber for positive/negative/neutral) flowing between service nodes. Control panels let you adjust the event generation rate, drag a traffic split slider between v1 and v2, and watch pods scale in response. A cost calculator estimates hourly spend based on active pod count.

### CloudEvents Contract

All inter-service communication uses the CloudEvents 1.0 specification:

| Event Type | Producer | Consumers |
|---|---|---|
| `com.sentinelflow.interaction` | Event Generator | Sentiment Analyzer, Priority Classifier |
| `com.sentinelflow.sentiment.result` | Sentiment Analyzer | Dashboard Backend |
| `com.sentinelflow.priority.result` | Priority Classifier | Alert Service, Dashboard Backend |
| `com.sentinelflow.alert` | Alert Service | Dashboard Backend |

This contract means any service can be replaced, versioned, or scaled independently. Adding a new processor — say, a language detector — requires only a new Trigger on the broker. No existing service needs to change.

### Scale-to-Zero and Autoscaling

Every processing service (sentiment, priority, alert) is configured with `minScale: 0` and Knative's KPA (Knative Pod Autoscaler) targeting 10 concurrent requests per pod. When no events flow, these services scale to zero — no pods, no compute cost. When a burst arrives, KPA spins up pods in response. The event generator and dashboard backend are pinned at `minScale: 1` because they need to be always-available (generating events and maintaining WebSocket connections respectively).

This is where container image size directly impacts user experience: every scale-from-zero event requires pulling and starting the container image. An 8 MB image pulls in under a second even on modest bandwidth. A 200 MB image with a full OS would add seconds of latency to every cold start.

## Multi-Cloud and the Portability Argument

A key reason to build on Knative rather than a proprietary serverless platform is portability. SentinelFlow's manifests — the Knative Services, Broker, and Triggers — are the same YAML regardless of where Kubernetes runs. This isn't theoretical: Knative runs on bare-metal clusters, on-premises virtualised infrastructure, and every major cloud provider.

### The Lock-In Problem with Proprietary Serverless

AWS Lambda, Azure Functions, and Google Cloud Functions each solve the same problem — run code in response to events, scale automatically, pay per invocation — but they solve it with incompatible APIs, proprietary event formats, and platform-specific deployment tooling.

An ETL pipeline built on AWS Lambda with EventBridge triggers, SQS queues, and Step Functions orchestration cannot move to Azure without rewriting every integration point. The business logic might be portable, but the glue — event routing, scaling configuration, deployment — is not. For organisations operating across multiple clouds (by strategy or by acquisition), this means maintaining parallel implementations of the same pipeline.

Knative eliminates this layer of lock-in. The Knative Serving API defines how services scale. The Knative Eventing API defines how events route. CloudEvents defines the wire format. None of these are cloud-specific.

### Where Knative Runs Today

**On-premises and edge:** Knative runs on any conformant Kubernetes distribution. This includes enterprise platforms like VMware Tanzu (now VKS — VMware Kubernetes Services), Red Hat OpenShift, and Rancher. For organisations with data sovereignty requirements or latency-sensitive workloads, the same SentinelFlow manifests deploy to an on-premises cluster without modification.

**Google Cloud:** Google Cloud Run is built on Knative Serving. Knative Services deploy directly to Cloud Run with `gcloud run services replace service.yaml`. Cloud Run for Anthos extends this to GKE clusters. Google also offers fully managed Knative Eventing through Eventarc.

**Azure:** Azure Kubernetes Service (AKS) supports Knative as an add-on. Azure Container Apps, while not Knative-native, shares the same design principles (scale-to-zero, event-driven activation) and supports deploying from Knative-compatible container images built with ko.

**AWS:** Amazon EKS runs Knative with standard Helm installation. AWS also offers integrations through Triggermesh (now part of the CNCF ecosystem) for bridging AWS-native event sources (S3, SQS, DynamoDB Streams) into Knative Eventing as CloudEvents.

### What Portability Looks Like in Practice

SentinelFlow's deployment is defined entirely in Kubernetes-native YAML:

| Manifest | Knative API | Cloud-Specific? |
|---|---|---|
| `00-namespace.yaml` | Core Kubernetes | No |
| `01-rbac.yaml` | Core Kubernetes | No |
| `02-broker.yaml` | `eventing.knative.dev/v1` | No |
| `03-services.yaml` | `serving.knative.dev/v1` | No |
| `04-triggers.yaml` | `eventing.knative.dev/v1` | No |
| `05-traffic-split.yaml` | `serving.knative.dev/v1` | No |

The only cloud-specific configuration is the container registry URL in `skaffold.yaml` — and ko handles multi-registry publishing natively. Build once, push to `gcr.io`, `acr.io`, and a private on-premises registry simultaneously.

This portability extends to the operational model. The same `skaffold run` command deploys SentinelFlow to a local Kind cluster for development, a VKS cluster on-premises for staging, and a GKE cluster in production. The scaling behaviour, event routing, and traffic splitting work identically because they're defined by the Knative specification, not by cloud provider implementation details.

### Multi-Cloud as a Scaling Strategy

For AI and ETL workloads specifically, multi-cloud portability unlocks practical scaling strategies:

- **GPU availability:** Run inference workloads wherever GPU capacity is available. If GCP A100s are exhausted in your region, deploy the same Knative Service to AKS with NVIDIA GPU node pools — no code changes, just a different `kubectl` context.
- **Data locality:** Process data where it lives. An on-premises Knative cluster handles sensitive data that cannot leave the building, while cloud clusters handle public data with elastic scaling.
- **Cost arbitrage:** Spot/preemptible instances have different pricing and availability across clouds. Knative's scale-to-zero tolerance for pod interruption (the service just scales back up) makes it naturally suited to spot instances.
- **Regulatory compliance:** Deploy the same pipeline to region-specific clusters — EU data stays on EU clusters, US data on US clusters — without maintaining separate codebases.

The combination of minimal container images (fast pull times on any infrastructure), CloudEvents (vendor-neutral wire format), and Knative APIs (portable scaling and routing) means the entire SentinelFlow pipeline is genuinely cloud-agnostic. The same 8 MB ko-built image starts in under a second whether it's running on a rack in a data centre or a managed node pool in the cloud.

## The Unikernel Promise

A unikernel is a specialised, single-address-space machine image that bundles an application with only the OS primitives it needs. No shell, no package manager, no unused drivers. The result is an image measured in kilobytes that boots in single-digit milliseconds.

For event-driven serverless workloads that scale to zero, this sounds ideal. Every cold start pays the full boot cost, so smaller and faster directly translates to better latency and lower cost.

### The Reality for Kubernetes Workloads

Three unikernel projects are mature enough to evaluate seriously:

**Unikraft** is the most active unikernel project. It can produce OCI-compatible images, but requires `runu` — a custom OCI runtime — installed on every cluster node via a Kubernetes `RuntimeClass`. No managed Kubernetes provider supports this. You would need full control of the node OS, which rules out most production environments and all managed Knative offerings.

**NanoVMs (Ops)** takes a different approach: it replaces Kubernetes entirely, running unikernel instances directly on a hypervisor. This is architecturally incompatible with Knative's scale-to-zero model, which relies on the Kubernetes pod lifecycle. You cannot have Knative's Activator intercept traffic and wake a NanoVMs instance — the orchestration models are fundamentally different.

**gVisor** is sometimes mentioned alongside unikernels but it is a sandboxed container runtime, not a unikernel. It intercepts syscalls for security isolation but does nothing to reduce image size or boot time. If anything, gVisor adds overhead.

The conclusion: **true unikernels are not viable for Knative workloads today.** The integration gap between unikernel runtimes and the Kubernetes/Knative orchestration layer is too wide.

## The Practical Alternative: Unikernel-Like OCI Containers

If we can't use actual unikernels, how close can we get within the OCI container model?

The answer involves three layers:

1. **Fully static Go binaries** — `CGO_ENABLED=0` produces a binary with no libc dependency, no dynamic linking, and no runtime requirement beyond Linux syscalls
2. **Distroless base images** — `gcr.io/distroless/static:nonroot` is ~2 MB and contains only CA certificates and timezone data. No shell, no package manager, no libc
3. **Single-layer image construction** — tools like ko produce images with exactly two layers: the base image and your binary

The result is an 8-10 MB container image that boots in under 20 milliseconds. It's not a unikernel — there's still a container runtime and a Linux kernel beneath it — but it shares the key properties: minimal attack surface, near-instant startup, and nothing extraneous in the image.

## Ko: Purpose-Built for Go on Kubernetes

[Ko](https://ko.build) was created by Google engineers working on Knative. It builds Go binaries and packages them into OCI images without a Dockerfile, without a Docker daemon, and without a multi-stage build.

### How Ko Works

A traditional Go container build looks like this:

```dockerfile
FROM golang:1.26-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /myservice .

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /myservice /myservice
USER nonroot:nonroot
ENTRYPOINT ["/myservice"]
```

With ko, this entire Dockerfile disappears. Ko reads your Go source, compiles it with the flags you specify, and constructs an OCI image with the distroless base and your binary — all in one step.

In Skaffold, the configuration is declarative:

```yaml
build:
  artifacts:
    - image: my-service
      context: services/my-service
      ko:
        main: .
        flags: ["-trimpath"]
        ldflags: ["-s", "-w", "-buildid="]
        env: ["CGO_ENABLED=0"]
```

The shared base image is configured once in `.ko.yaml`:

```yaml
defaultBaseImage: gcr.io/distroless/static:nonroot
```

### What Ko Eliminates

| Concern | Dockerfile approach | Ko approach |
|---|---|---|
| Build environment | Managed per Dockerfile | Go toolchain on host (or CI) |
| Docker daemon | Required | Not required |
| Layer caching | Manual (COPY go.mod first) | Automatic |
| Multi-arch builds | `docker buildx` setup | Built-in (`--platform`) |
| Base image config | Per Dockerfile | Single `.ko.yaml` |
| SBOM generation | Separate tooling | Built-in |

For SentinelFlow, switching to ko eliminated six Dockerfiles — one per Go service. The dashboard frontend (Node.js/nginx) kept its Dockerfile because ko is Go-specific.

## Build Flags That Matter

Not all optimisation flags are worth using. Here's what we chose and why:

### Flags We Use

| Flag | Effect | Size Impact |
|---|---|---|
| `-s` | Strip symbol table | ~10-15% reduction |
| `-w` | Strip DWARF debug info | ~5-10% reduction |
| `-trimpath` | Remove filesystem paths from binary | Marginal size reduction, but improves reproducibility |
| `-buildid=` | Clear build ID | Marginal, improves reproducibility |
| `CGO_ENABLED=0` | Fully static binary, no libc | Enables distroless base |

### Flags We Rejected

| Flag | Why Not |
|---|---|
| `-gcflags="-B"` | Disables bounds checking. This is unsafe in production — it trades correctness for a negligible performance gain |
| UPX compression | Adds 150-300ms decompression to every cold start and increases RSS by 2.7x at runtime. For scale-to-zero workloads where cold start latency is critical, this is counterproductive |
| `FROM scratch` | Saves ~2 MB over distroless but requires manually managing CA certificates, `/etc/passwd`, and `nsswitch.conf`. The maintenance burden isn't worth 2 MB |
| TinyGo | Doesn't support the full `net/http` standard library or the CloudEvents SDK that Knative event processors depend on |

## SBOMs: Supply Chain Security for Free

A Software Bill of Materials (SBOM) is a machine-readable inventory of every component in your software — every dependency, its version, and its provenance. SBOMs have moved from nice-to-have to requirement: the US Executive Order 14028 on cybersecurity mandates them for software sold to the federal government, and frameworks like SLSA (Supply Chain Levels for Software Artifacts) use them as a baseline.

### Ko's Built-In SBOM Generation

Ko generates an SPDX SBOM for every image it builds, attached as an OCI image layer. No additional tooling, no CI pipeline steps, no configuration — it happens automatically.

The SBOM includes:

- **Go module dependencies** — every module in `go.sum` with its exact version and hash
- **The Go toolchain version** — which compiler built the binary
- **Base image provenance** — which distroless image tag and digest was used

You can inspect an image's SBOM with:

```bash
cosign verify-attestation --type spdx <image-ref>
```

Or extract it directly:

```bash
crane export <image-ref> - | tar -xf - --include='*.spdx.json'
```

### Why This Matters for Knative Services

Knative services scale to zero and create new instances on demand. In a traditional deployment, you might scan a running container for vulnerabilities. With scale-to-zero, there may be no running container to scan. SBOMs attached to the image itself mean your security tooling can assess vulnerabilities regardless of whether the service is currently scaled up.

Combined with image signing (via cosign/sigstore), you get a verifiable chain:

1. Ko builds the binary and generates the SBOM
2. The SBOM is attached to the OCI image as an attestation
3. Cosign signs the image and its attestations
4. Kubernetes admission controllers (like Kyverno or OPA Gatekeeper) can enforce that only signed images with valid SBOMs are deployed

### SBOM-Driven Vulnerability Response

When a CVE is published against a Go module, you can query your container registry's SBOMs to find every image that includes the affected dependency — without pulling or running a single container. For an event-driven architecture with many small services, this turns a potentially slow audit into an instant registry query.

## Results: SentinelFlow Before and After

With the architecture described above — six Go services processing CloudEvents through a Knative broker — here's the impact of switching from Dockerfiles to ko:

| Service | Before (Docker) | After (Ko) | Notes |
|---|---|---|---|
| event-generator | ~10-12 MB | ~8-10 MB | Static binary + distroless |
| sentiment-v1 | ~10-12 MB | ~8-10 MB | Same pattern |
| sentiment-v2 | ~10-12 MB | ~8-10 MB | Same pattern |
| priority-classifier | ~10-12 MB | ~8-10 MB | Same pattern |
| alert-service | ~10-12 MB | ~8-10 MB | Same pattern |
| dashboard-backend | ~35-45 MB | ~33-43 MB | k8s client-go dominates |
| dashboard-frontend | ~50-60 MB | ~50-60 MB | Unchanged (nginx) |

The per-service size reduction is modest (~2 MB) because the existing Dockerfiles were already well-optimised with multi-stage builds and distroless bases. The wins are operational:

- **Six fewer Dockerfiles** to maintain, review, and keep consistent
- **No Docker daemon** required for builds — ko works directly with the Go toolchain and OCI registries
- **Multi-arch by default** — `ko build --platform=linux/amd64,linux/arm64` with no buildx configuration
- **Automatic SBOMs** — every image includes a dependency inventory with no additional tooling
- **Reproducible builds** — `-trimpath` and `-buildid=` produce identical binaries from identical source

## Beyond the Demo: AI Workflows, Workbenches, and Scalable ETL

SentinelFlow is a demo, but the patterns it demonstrates — event fan-out, scale-to-zero processors, canary model rollout, and real-time observability — map directly onto production AI and data engineering workloads. The architecture is a blueprint for building scalable ETL pipelines and AI inference services where you only pay for what you use.

### The ETL Pattern Hiding in Plain Sight

SentinelFlow's event pipeline is an ETL pipeline. The event generator is the **Extract** phase — ingesting raw customer interactions from multiple channels. The sentiment analyser and priority classifier are the **Transform** phase — enriching raw data with derived scores and classifications in parallel. The dashboard backend is the **Load** phase — aggregating results and making them queryable in real time.

What makes this ETL architecture different from a traditional batch pipeline is that every stage scales independently based on its own backpressure. If sentiment analysis is the bottleneck, KPA scales up more sentiment pods while the priority classifier stays at one. If incoming data volume drops to zero overnight, every transform stage scales to zero — no idle compute, no wasted spend. When the morning spike arrives, pods come back in under a second thanks to the minimal container images.

![Traditional vs Knative ETL](docs/diagrams/etl-comparison.drawio.svg)

This scales to serious data volumes. Knative's KPA can target a specific concurrency per pod — SentinelFlow uses 10 — and scale to a configured maximum. At 1000 events/second with 10 concurrent requests per pod, the system automatically runs ~100 transform pods across the pipeline stages. Drop to 0 events/second and within 30 seconds every transform pod is gone.

### AI Inference Pipelines

Replace SentinelFlow's keyword-based sentiment analyser with an LLM inference endpoint and the architecture doesn't change — but the economics become far more compelling.

AI inference workloads are characterised by:

- **Bursty demand** — user-facing AI features see traffic spikes, not steady load
- **Expensive compute** — GPU-backed pods cost 10-100x more than CPU pods
- **Model iteration** — new model versions need safe rollout with side-by-side comparison

Knative addresses all three. Scale-to-zero means you aren't paying for GPU pods at 3am when no one is using the feature. Autoscaling means a sudden spike in inference requests spawns more pods automatically rather than queuing or dropping requests. And the canary deployment pattern SentinelFlow demonstrates for v1/v2 sentiment analysis applies directly to model rollout: route 10% of traffic to the new model, compare accuracy and latency in the dashboard, then ramp up if the metrics look good.

The fan-out pattern is equally relevant. A single user request to an AI application often requires multiple processing steps — embedding generation, retrieval, inference, post-processing, safety filtering. Each step can be a separate Knative service behind the broker, scaled independently. The embedding service might need one pod while the inference service needs ten. A traditional monolithic inference server would scale the entire stack uniformly, wasting compute on the cheaper stages.

![AI Inference Pipeline on Knative](docs/diagrams/ai-inference-pipeline.drawio.svg)

### AI Workbenches and Interactive Environments

Data science workbenches — environments where researchers iteratively develop models, run experiments, and visualise results — have a specific scaling problem: they need heavy backend compute intermittently but must remain responsive when idle.

SentinelFlow's dashboard demonstrates this pattern. The frontend maintains a persistent WebSocket connection to a lightweight backend (`minScale: 1`). When the user triggers an experiment — adjusting the event rate, changing the traffic split — the backend dispatches work to processors that scale from zero. Results stream back through the broker to the dashboard in real time.

For an AI workbench, this translates to:

| SentinelFlow Component | Workbench Equivalent |
|---|---|
| Dashboard Frontend | Notebook UI / experiment dashboard |
| Dashboard Backend | Session manager (always running, lightweight) |
| Event Generator | Data source connector / batch job trigger |
| Sentiment Analyzer v1/v2 | Model training / inference workers |
| Priority Classifier | Data validation / feature engineering |
| Alert Service | Experiment alerting (training complete, anomaly detected) |
| Broker | Central event bus connecting all components |

The cost model is attractive: the session manager and UI stay running at minimal cost (one lightweight pod each), while training jobs, data processing, and inference workers scale to zero between experiments. A researcher running one experiment per hour pays for compute during those experiments, not for the 50 minutes of idle time between them.

### Why Minimal Containers Matter More for AI Workloads

The container size optimisation described in this post becomes more important — not less — when applied to AI and ETL pipelines:

**Cold start frequency is higher.** Scale-to-zero ETL stages might cold-start hundreds of times per day as data batches arrive. Each cold start pulls the container image. At 8 MB per service, six services cold-starting simultaneously pull 48 MB total. At 200 MB per service (a typical Python ML image), that's 1.2 GB — enough to saturate node bandwidth and delay processing by seconds.

**Parallel fan-out amplifies the problem.** When the broker fans an event to five processors simultaneously, all five might cold-start at once. The image pull storm is proportional to (image size x fan-out factor). Smaller images reduce this multiplicatively.

**ETL pipelines run on schedules.** A nightly batch job that scales from zero, processes data, and scales back to zero will cold-start every single night. Over a year, that's 365 cold starts per service. Shaving 5 seconds off each cold start through smaller images saves 30 minutes per service per year — and more importantly, reduces the window where incoming data queues rather than processes.

**Multi-arch matters for cost.** ARM instances (Graviton on AWS, Ampere on GCP) are 20-40% cheaper than x86 for compute-bound workloads. Ko's built-in multi-arch support means you can build `linux/amd64` and `linux/arm64` images from the same source and deploy to mixed-architecture clusters without maintaining separate Dockerfiles.

### Putting It Together: A Scalable ETL Reference

To adapt SentinelFlow's architecture for a production ETL pipeline:

1. **Replace the event generator** with a Knative Source — `KafkaSource`, `GCSSource`, or `ApiServerSource` — that emits CloudEvents when new data arrives
2. **Replace the sentiment/priority services** with your transform logic — data validation, enrichment, ML feature extraction, model inference — each as an independent Knative Service
3. **Use the broker's filter triggers** to route events by type, so each transform stage only receives the events it cares about
4. **Keep the dashboard pattern** for operational visibility — a lightweight backend aggregating pipeline metrics over WebSocket to a monitoring UI
5. **Use the canary pattern** for transform version upgrades — route 10% of data through the new version, compare output quality, then ramp up

The result is an ETL pipeline that costs nothing when idle, scales linearly with data volume, supports safe rollout of new processing logic, and cold-starts in under a second thanks to minimal container images.

## Practical Guidance

If you're building Go services for Kubernetes or Knative:

1. **Start with ko** if you're writing pure Go services. There's no reason to maintain Dockerfiles for `CGO_ENABLED=0` Go binaries.

2. **Use `gcr.io/distroless/static:nonroot`** as your base. Don't go to `scratch` unless you have a specific reason and are prepared to manage CA certs yourself.

3. **Apply `-s -w -trimpath -buildid=`** as standard build flags. The size and reproducibility benefits have no downside.

4. **Don't use UPX** for serverless workloads. The decompression penalty on every cold start outweighs the storage savings.

5. **Don't chase unikernels** for Kubernetes workloads today. The runtime integration isn't there. A static Go binary on distroless is functionally equivalent for most purposes.

6. **Leverage the free SBOMs** ko generates. Connect them to your vulnerability scanning and admission control pipeline.

The gap between a minimal OCI container and a true unikernel is narrower than it appears. For Knative event processors, an 8 MB image that boots in 20ms and includes a signed SBOM is a better engineering trade-off than chasing unikernel runtimes that don't integrate with your orchestration layer.
