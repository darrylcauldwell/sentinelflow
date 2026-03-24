# Software Bill of Materials (SBOM) -- SentinelFlow

**Document generated:** 2026-03-22
**SBOM format:** Custom Markdown (human-readable)
**Specification reference:** Aligned with NTIA minimum elements for SBOM

---

## 1. Project Overview

| Field               | Value                                                                 |
|---------------------|-----------------------------------------------------------------------|
| **Project name**    | SentinelFlow                                                          |
| **Version**         | 0.1.0                                                                 |
| **Description**     | Event-driven customer interaction pipeline built on Knative Serving and Eventing, demonstrating CloudEvents routing, autoscaling, canary deployments, and real-time dashboard visualisation. |
| **Repository**      | github.com/darrylcauldwell/sentinelflow                               |
| **Go version**      | 1.23                                                                  |
| **Node.js version** | 22 (alpine)                                                           |
| **Total components**| 7 deployable services                                                 |

### Component Inventory

| # | Service                | Type       | Language       | Knative Kind |
|---|------------------------|------------|----------------|--------------|
| 1 | event-generator        | Microservice | Go 1.23      | Serving      |
| 2 | sentiment-analyzer-v1  | Microservice | Go 1.23      | Serving      |
| 3 | sentiment-analyzer-v2  | Microservice | Go 1.23      | Serving      |
| 4 | priority-classifier    | Microservice | Go 1.23      | Serving      |
| 5 | alert-service          | Microservice | Go 1.23      | Serving      |
| 6 | dashboard-backend      | API/WebSocket| Go 1.23      | Serving      |
| 7 | dashboard-frontend     | SPA          | TypeScript/React | Serving   |

---

## 2. Container Base Images

All Go services use an identical multi-stage Dockerfile pattern. The frontend uses a Node.js build stage and an nginx runtime stage.

### Go Services (event-generator, sentiment-v1, sentiment-v2, priority-classifier, alert-service, dashboard-backend)

| Stage   | Base Image                           | Notes                                    |
|---------|--------------------------------------|------------------------------------------|
| Build   | `golang:1.23-alpine`                 | Alpine-based Go toolchain                |
| Runtime | `gcr.io/distroless/static:nonroot`   | Google distroless, runs as nonroot user  |

Build flags: `CGO_ENABLED=0 GOOS=linux -ldflags="-s -w"` (static binary, stripped symbols).

### Dashboard Frontend

| Stage   | Base Image         | Notes                                      |
|---------|--------------------|---------------------------------------------|
| Build   | `node:22-alpine`   | Node.js 22 LTS on Alpine Linux             |
| Runtime | `nginx:alpine`     | nginx on Alpine Linux, serves static files  |

---

## 3. Go Dependencies (per service)

### 3.1 event-generator

**Module:** `github.com/darrylcauldwell/sentinelflow/event-generator`

| Package | Version | Type | License | Purpose |
|---------|---------|------|---------|---------|
| `github.com/cloudevents/sdk-go/v2` | v2.15.2 | Direct | Apache-2.0 | CloudEvents SDK for producing and consuming CNCF CloudEvents |
| `github.com/google/uuid` | v1.6.0 | Direct | BSD-3-Clause | UUID generation for event IDs |

### 3.2 sentiment-analyzer-v1

**Module:** `github.com/darrylcauldwell/sentinelflow/sentiment-v1`

| Package | Version | Type | License | Purpose |
|---------|---------|------|---------|---------|
| `github.com/cloudevents/sdk-go/v2` | v2.15.2 | Direct | Apache-2.0 | CloudEvents SDK for producing and consuming CNCF CloudEvents |
| `github.com/google/uuid` | v1.6.0 | Direct | BSD-3-Clause | UUID generation for event IDs |
| `github.com/json-iterator/go` | v1.1.12 | Indirect | MIT | High-performance JSON encoding/decoding (CloudEvents SDK dependency) |
| `github.com/modern-go/concurrent` | v0.0.0-20180306012644 | Indirect | Apache-2.0 | Concurrency utilities (json-iterator dependency) |
| `github.com/modern-go/reflect2` | v1.0.2 | Indirect | Apache-2.0 | Reflection utilities (json-iterator dependency) |
| `go.uber.org/multierr` | v1.11.0 | Indirect | MIT | Error aggregation (zap dependency) |
| `go.uber.org/zap` | v1.27.0 | Indirect | MIT | Structured logging (CloudEvents SDK dependency) |

### 3.3 sentiment-analyzer-v2

**Module:** `github.com/darrylcauldwell/sentinelflow/sentiment-v2`

| Package | Version | Type | License | Purpose |
|---------|---------|------|---------|---------|
| `github.com/cloudevents/sdk-go/v2` | v2.15.2 | Direct | Apache-2.0 | CloudEvents SDK for producing and consuming CNCF CloudEvents |
| `github.com/google/uuid` | v1.6.0 | Direct | BSD-3-Clause | UUID generation for event IDs |
| `github.com/json-iterator/go` | v1.1.12 | Indirect | MIT | High-performance JSON encoding/decoding (CloudEvents SDK dependency) |
| `github.com/modern-go/concurrent` | v0.0.0-20180306012644 | Indirect | Apache-2.0 | Concurrency utilities (json-iterator dependency) |
| `github.com/modern-go/reflect2` | v1.0.2 | Indirect | Apache-2.0 | Reflection utilities (json-iterator dependency) |
| `go.uber.org/multierr` | v1.11.0 | Indirect | MIT | Error aggregation (zap dependency) |
| `go.uber.org/zap` | v1.27.0 | Indirect | MIT | Structured logging (CloudEvents SDK dependency) |

### 3.4 priority-classifier

**Module:** `github.com/darrylcauldwell/sentinelflow/priority-classifier`

| Package | Version | Type | License | Purpose |
|---------|---------|------|---------|---------|
| `github.com/cloudevents/sdk-go/v2` | v2.15.2 | Direct | Apache-2.0 | CloudEvents SDK for producing and consuming CNCF CloudEvents |
| `github.com/google/uuid` | v1.6.0 | Direct | BSD-3-Clause | UUID generation for event IDs |

### 3.5 alert-service

**Module:** `github.com/darrylcauldwell/sentinelflow/alert-service`

| Package | Version | Type | License | Purpose |
|---------|---------|------|---------|---------|
| `github.com/cloudevents/sdk-go/v2` | v2.15.2 | Direct | Apache-2.0 | CloudEvents SDK for producing and consuming CNCF CloudEvents |
| `github.com/google/uuid` | v1.6.0 | Direct | BSD-3-Clause | UUID generation for event IDs |

### 3.6 dashboard-backend

**Module:** `github.com/darrylcauldwell/sentinelflow/dashboard-backend`

#### Direct Dependencies

| Package | Version | Type | License | Purpose |
|---------|---------|------|---------|---------|
| `github.com/gorilla/websocket` | v1.5.3 | Direct | BSD-2-Clause | WebSocket protocol implementation for real-time dashboard communication |
| `k8s.io/api` | v0.31.1 | Direct | Apache-2.0 | Kubernetes API type definitions for pod and service objects |
| `k8s.io/apimachinery` | v0.31.1 | Direct | Apache-2.0 | Kubernetes API machinery (meta types, serialisation, watch) |
| `k8s.io/client-go` | v0.31.1 | Direct | Apache-2.0 | Kubernetes Go client for watching pods and managing Knative services |

#### Indirect Dependencies

| Package | Version | License | Purpose |
|---------|---------|---------|---------|
| `github.com/davecgh/go-spew` | v1.1.2-0.20180830191138 | ISC | Deep pretty printer for Go data structures |
| `github.com/emicklei/go-restful/v3` | v3.12.1 | MIT | RESTful web services framework (k8s dependency) |
| `github.com/evanphx/json-patch` | v5.9.0+incompatible | BSD-3-Clause | JSON patch implementation (k8s dependency) |
| `github.com/fxamacker/cbor/v2` | v2.7.0 | MIT | CBOR encoding/decoding (k8s dependency) |
| `github.com/go-logr/logr` | v1.4.2 | Apache-2.0 | Logging interface (k8s dependency) |
| `github.com/go-openapi/jsonpointer` | v0.21.0 | Apache-2.0 | JSON Pointer (RFC 6901) implementation |
| `github.com/go-openapi/jsonreference` | v0.21.0 | Apache-2.0 | JSON Reference (draft-pbryan-zyp-json-ref-03) implementation |
| `github.com/go-openapi/swag` | v0.23.0 | Apache-2.0 | Swagger helpers |
| `github.com/gogo/protobuf` | v1.3.2 | BSD-3-Clause | Protocol Buffers for Go with gadgets |
| `github.com/golang/protobuf` | v1.5.4 | BSD-3-Clause | Go support for Protocol Buffers |
| `github.com/google/gnostic-models` | v0.6.9-0.20230804172637 | Apache-2.0 | OpenAPI model types (k8s dependency) |
| `github.com/google/go-cmp` | v0.6.0 | BSD-3-Clause | Value comparison for Go |
| `github.com/google/gofuzz` | v1.2.0 | Apache-2.0 | Fuzzing library (k8s dependency) |
| `github.com/google/uuid` | v1.6.0 | BSD-3-Clause | UUID generation |
| `github.com/imdario/mergo` | v0.3.16 | BSD-3-Clause | Struct merging utility |
| `github.com/josharian/intern` | v1.0.0 | MIT | String interning |
| `github.com/json-iterator/go` | v1.1.12 | MIT | High-performance JSON encoding/decoding |
| `github.com/mailru/easyjson` | v0.7.7 | MIT | Fast JSON serialiser |
| `github.com/modern-go/concurrent` | v0.0.0-20180306012644 | Apache-2.0 | Concurrency utilities |
| `github.com/modern-go/reflect2` | v1.0.2 | Apache-2.0 | Reflection utilities |
| `github.com/munnerz/goautoneg` | v0.0.0-20191010083416 | BSD-3-Clause | HTTP content negotiation |
| `github.com/pkg/errors` | v0.9.1 | BSD-2-Clause | Error wrapping with stack traces |
| `github.com/spf13/pflag` | v1.0.5 | BSD-3-Clause | POSIX/GNU-style flags |
| `github.com/x448/float16` | v0.8.4 | MIT | IEEE 754 half-precision floating-point |
| `go.uber.org/multierr` | v1.11.0 | MIT | Error aggregation |
| `go.uber.org/zap` | v1.27.0 | MIT | Structured logging |
| `golang.org/x/net` | v0.28.0 | BSD-3-Clause | Extended networking libraries |
| `golang.org/x/oauth2` | v0.22.0 | BSD-3-Clause | OAuth 2.0 client |
| `golang.org/x/sys` | v0.24.0 | BSD-3-Clause | Low-level OS interaction |
| `golang.org/x/term` | v0.23.0 | BSD-3-Clause | Terminal handling |
| `golang.org/x/text` | v0.17.0 | BSD-3-Clause | Text processing |
| `golang.org/x/time` | v0.6.0 | BSD-3-Clause | Time utilities (rate limiting) |
| `google.golang.org/protobuf` | v1.34.2 | BSD-3-Clause | Go support for Protocol Buffers (v2 API) |
| `gopkg.in/inf.v0` | v0.9.1 | BSD-3-Clause | Arbitrary-precision decimal arithmetic |
| `gopkg.in/yaml.v2` | v2.4.0 | Apache-2.0 | YAML support |
| `gopkg.in/yaml.v3` | v3.0.1 | MIT | YAML support (v3) |
| `k8s.io/klog/v2` | v2.130.1 | Apache-2.0 | Kubernetes logging |
| `k8s.io/kube-openapi` | v0.0.0-20240808142205 | Apache-2.0 | Kubernetes OpenAPI utilities |
| `k8s.io/utils` | v0.0.0-20240821151609 | Apache-2.0 | Kubernetes utility libraries |
| `sigs.k8s.io/json` | v0.0.0-20221116044647 | Apache-2.0 | JSON utilities (k8s-sigs) |
| `sigs.k8s.io/structured-merge-diff/v4` | v4.4.1 | Apache-2.0 | Structured merge/diff for Kubernetes |
| `sigs.k8s.io/yaml` | v1.4.0 | MIT | YAML marshalling via JSON roundtrip |

---

## 4. JavaScript/TypeScript Dependencies

**Package:** `sentinelflow-dashboard` (v0.1.0)

### Runtime Dependencies

| Package | Version Constraint | License | Purpose |
|---------|-------------------|---------|---------|
| `react` | ^19.0.0 | MIT | UI component library |
| `react-dom` | ^19.0.0 | MIT | React DOM rendering |
| `recharts` | ^2.15.0 | MIT | Charting library built on React and D3 |
| `lucide-react` | ^0.468.0 | ISC | Icon library (fork of Feather Icons) |

### Dev Dependencies

| Package | Version Constraint | License | Purpose |
|---------|-------------------|---------|---------|
| `@types/react` | ^19.0.0 | MIT | TypeScript type definitions for React |
| `@types/react-dom` | ^19.0.0 | MIT | TypeScript type definitions for React DOM |
| `@vitejs/plugin-react` | ^4.3.0 | MIT | Vite plugin for React (Fast Refresh, JSX transform) |
| `autoprefixer` | ^10.4.20 | MIT | PostCSS plugin for vendor-prefixed CSS |
| `postcss` | ^8.4.49 | MIT | CSS transformation tool |
| `tailwindcss` | ^3.4.17 | MIT | Utility-first CSS framework |
| `typescript` | ^5.7.0 | Apache-2.0 | TypeScript compiler |
| `vite` | ^6.0.0 | MIT | Frontend build tool and dev server |

---

## 5. Build and Deployment Tools

| Tool | Version / API | Purpose |
|------|---------------|---------|
| **Skaffold** | API `v4beta11` | Local development workflow: build, push, and deploy to Kubernetes |
| **Docker** | Multi-stage builds | Container image construction for all 7 services |
| **kubectl** | (via Skaffold `deploy.kubectl`) | Manifest application to cluster |
| **Knative Serving** | API `serving.knative.dev/v1` | Serverless workload management, autoscaling, traffic splitting |
| **Knative Eventing** | API `eventing.knative.dev/v1` | Event broker, triggers, and CloudEvents routing |

### Skaffold Configuration

- **Tag policy:** `sha256` (content-addressable image tags)
- **Build artifacts:** 7 Docker images
- **Manifests:** 6 raw YAML files applied via kubectl
- **Manifest files:** `00-namespace.yaml`, `01-rbac.yaml`, `02-broker.yaml`, `03-services.yaml`, `04-triggers.yaml`, `05-traffic-split.yaml`

---

## 6. Runtime Infrastructure Dependencies

| Dependency | API Version | Minimum Compatible Version | Purpose |
|------------|-------------|---------------------------|---------|
| **Kubernetes** | `v1`, `rbac.authorization.k8s.io/v1` | v1.29+ (implied by client-go v0.31.1) | Container orchestration |
| **Knative Serving** | `serving.knative.dev/v1` | v1.12+ | Serverless service deployment, autoscaling, traffic splitting |
| **Knative Eventing** | `eventing.knative.dev/v1` | v1.12+ | Event broker and trigger-based routing |

### Kubernetes API Resources Used

| API Group | Kind | Used By |
|-----------|------|---------|
| `v1` | `Namespace` | `00-namespace.yaml` |
| `v1` | `ServiceAccount` | `01-rbac.yaml` |
| `rbac.authorization.k8s.io/v1` | `ClusterRole`, `ClusterRoleBinding` | `01-rbac.yaml` |
| `serving.knative.dev/v1` | `Service` | `03-services.yaml`, `05-traffic-split.yaml` |
| `eventing.knative.dev/v1` | `Broker` | `02-broker.yaml` |
| `eventing.knative.dev/v1` | `Trigger` | `04-triggers.yaml` |

### Knative Features Used

- **Autoscaling annotations:** `min-scale`, `max-scale`, `target`, `scale-down-delay`, `window`
- **Traffic splitting:** Named revisions with percentage-based routing (canary deployment pattern)
- **Eventing injection:** Namespace-level label `eventing.knative.dev/injection: enabled`
- **Broker/Trigger model:** Central broker with type-based event filtering

---

## 7. License Summary

### Unique Licenses Found

| License | SPDX Identifier | Count | Permissive? |
|---------|-----------------|-------|-------------|
| Apache License 2.0 | Apache-2.0 | 23 packages | Yes |
| MIT License | MIT | 20 packages | Yes |
| BSD 3-Clause "New" | BSD-3-Clause | 16 packages | Yes |
| BSD 2-Clause "Simplified" | BSD-2-Clause | 2 packages | Yes |
| ISC License | ISC | 2 packages | Yes |

### License Compatibility

All dependencies use permissive open-source licenses. There are no copyleft (GPL, LGPL, AGPL) or proprietary dependencies. All licenses are compatible with commercial use and redistribution without obligation to open-source derivative works.

### License by Ecosystem

| Ecosystem | Dominant License | Notes |
|-----------|-----------------|-------|
| Kubernetes / k8s.io | Apache-2.0 | CNCF project standard |
| CloudEvents SDK | Apache-2.0 | CNCF project standard |
| golang.org/x/* | BSD-3-Clause | Google Go team standard |
| React / Vite / npm | MIT | JavaScript ecosystem standard |
| Google packages | BSD-3-Clause / Apache-2.0 | Mixed depending on project |

---

## 8. Supply Chain Notes

### CNCF (Cloud Native Computing Foundation) Projects

The following dependencies originate from CNCF-governed projects with mature governance, security processes, and multi-vendor backing:

| Dependency | CNCF Status | Governance |
|------------|-------------|------------|
| `cloudevents/sdk-go` | CNCF Incubating (CloudEvents specification) | Multi-vendor steering committee |
| `k8s.io/client-go` | CNCF Graduated (Kubernetes) | Kubernetes SIG API Machinery |
| `k8s.io/api` | CNCF Graduated (Kubernetes) | Kubernetes SIG API Machinery |
| `k8s.io/apimachinery` | CNCF Graduated (Kubernetes) | Kubernetes SIG API Machinery |
| Knative Serving | CNCF Incubating | Knative Technical Oversight Committee |
| Knative Eventing | CNCF Incubating | Knative Technical Oversight Committee |

### Google-Maintained Packages

| Package | Maintained By | Notes |
|---------|---------------|-------|
| `google/uuid` | Google | Widely used, stable API |
| `google/go-cmp` | Google | Value comparison utility |
| `google/gofuzz` | Google | Fuzz testing (used by k8s) |
| `google/gnostic-models` | Google | OpenAPI models |
| `golang/protobuf` | Google | Protocol Buffers (legacy API, succeeded by `google.golang.org/protobuf`) |
| `google.golang.org/protobuf` | Google | Protocol Buffers (v2 API) |
| `golang.org/x/*` | Go Team (Google) | Official Go extended libraries |
| `gcr.io/distroless/static` | Google | Minimal container runtime image |

### Community-Maintained Packages

| Package | Maintainer(s) | Notes |
|---------|---------------|-------|
| `gorilla/websocket` | Gorilla Web Toolkit community | Was archived in Dec 2022, un-archived and returned to active maintenance under community stewardship in 2023 |
| `json-iterator/go` | Tao Wen (taowen) | High-performance JSON; widely adopted but development activity has slowed |
| `go.uber.org/zap` | Uber Go team | Well-maintained by Uber's open-source team |
| `go.uber.org/multierr` | Uber Go team | Well-maintained by Uber's open-source team |
| `pkg/errors` | Dave Cheney | Archived/frozen -- no new releases expected; superseded by stdlib `errors.Is`/`errors.As` |
| `imdario/mergo` | Dario Castane | Community maintained |
| `spf13/pflag` | Steve Francia | Widely used but infrequent updates; stable API |
| `recharts` | Recharts community | Active open-source project with multiple contributors |
| `lucide-react` | Lucide community | Fork of Feather Icons, actively maintained |
| `tailwindcss` | Tailwind Labs | Company-backed open source |
| `vite` | VoidZero Inc. + community | Company-backed open source (formerly Evan You) |

### Potential Single-Maintainer or Low-Activity Risks

| Package | Risk Level | Notes |
|---------|------------|-------|
| `github.com/pkg/errors` | Medium | Archived/frozen. No security patches forthcoming. Consider migrating to `fmt.Errorf` with `%w` and `errors.Is`/`errors.As`. |
| `github.com/json-iterator/go` | Low-Medium | Primary maintainer (taowen) has reduced activity. Last release (v1.1.12) was 2022. Widely depended upon but not actively developed. Pulled in transitively by CloudEvents SDK. |
| `github.com/modern-go/concurrent` | Low-Medium | Last commit in 2018. Minimal code surface, unlikely to need changes. |
| `github.com/modern-go/reflect2` | Low-Medium | Last significant update in 2022. Small utility package. |
| `github.com/munnerz/goautoneg` | Low | Single maintainer, minimal code. Stable and unlikely to need changes. |
| `github.com/x448/float16` | Low | Single maintainer, small focused library. |
| `github.com/josharian/intern` | Low | Single maintainer, trivially small package (string interning). |

### Base Image Supply Chain

| Image | Supplier | Update Cadence | Security Scanning |
|-------|----------|----------------|-------------------|
| `golang:1.23-alpine` | Docker Official Images (Go team) | Monthly patches | Docker Scout, Snyk |
| `gcr.io/distroless/static:nonroot` | Google Container Tools | Frequent rebuilds | Minimal attack surface (no shell, no package manager) |
| `node:22-alpine` | Docker Official Images (Node.js team) | Monthly patches | Docker Scout, Snyk |
| `nginx:alpine` | Docker Official Images (nginx team) | Monthly patches | Docker Scout, Snyk |

### Recommendations

1. **`pkg/errors` is archived.** The dashboard-backend pulls it transitively via k8s client-go. Monitor for removal in future client-go releases.
2. **`golang/protobuf` is legacy.** The v1 API is in maintenance mode. The v2 API (`google.golang.org/protobuf`) is already present as a transitive dependency. No action needed as both are pulled by k8s client-go.
3. **Pin Go version.** Consider updating to Go 1.23.x patch releases as they become available for security fixes.
4. **Container image scanning.** Integrate `trivy` or `grype` into CI to detect vulnerabilities in base images and compiled binaries.
5. **Dependency update cadence.** Use `dependabot` or `renovate` to track updates for both Go modules and npm packages.

---

*End of SBOM document.*
