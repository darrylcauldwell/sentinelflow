package handlers

import (
	"bytes"
	"encoding/json"
	"log"
	"net/http"
)

// SBOMService describes a single service in the project SBOM.
type SBOMService struct {
	Name           string `json:"name"`
	Version        string `json:"version"`
	Language       string `json:"language"`
	KnativeKind    string `json:"knative_kind"`
	Type           string `json:"type"`
	License        string `json:"license"`
	DirectDeps     int    `json:"direct_deps"`
	IndirectDeps   int    `json:"indirect_deps"`
	BuildImage     string `json:"build_image"`
	RuntimeImage   string `json:"runtime_image"`
}

// SBOMLicenseSummary describes a license type found in dependencies.
type SBOMLicenseSummary struct {
	License    string `json:"license"`
	SPDX       string `json:"spdx"`
	Count      int    `json:"count"`
	Permissive bool   `json:"permissive"`
}

// SBOMResponse is the full SBOM payload served at GET /api/sbom.
type SBOMResponse struct {
	ProjectName     string               `json:"project_name"`
	ProjectVersion  string               `json:"project_version"`
	Description     string               `json:"description"`
	Repository      string               `json:"repository"`
	GoVersion       string               `json:"go_version"`
	NodeVersion     string               `json:"node_version"`
	GeneratedDate   string               `json:"generated_date"`
	TotalComponents int                  `json:"total_components"`
	Services        []SBOMService        `json:"services"`
	Licenses        []SBOMLicenseSummary `json:"licenses"`
}

// sbomData is the embedded SBOM data derived from SBOM.md.
var sbomData = SBOMResponse{
	ProjectName:     "SentinelFlow",
	ProjectVersion:  "0.1.0",
	Description:     "Event-driven customer interaction pipeline built on Knative Serving and Eventing, demonstrating CloudEvents routing, autoscaling, canary deployments, and real-time dashboard visualisation.",
	Repository:      "github.com/darrylcauldwell/sentinelflow",
	GoVersion:       "1.26",
	NodeVersion:     "22 (alpine)",
	GeneratedDate:   "2026-03-22",
	TotalComponents: 7,
	Services: []SBOMService{
		{
			Name:         "event-generator",
			Version:      "0.1.0",
			Language:     "Go 1.26",
			KnativeKind:  "Serving",
			Type:         "Microservice",
			License:      "Apache-2.0",
			DirectDeps:   2,
			IndirectDeps: 5,
			BuildImage:   "golang:1.26-alpine",
			RuntimeImage: "gcr.io/distroless/static:nonroot",
		},
		{
			Name:         "sentiment-analyzer-v1",
			Version:      "0.1.0",
			Language:     "Go 1.26",
			KnativeKind:  "Serving",
			Type:         "Microservice",
			License:      "Apache-2.0",
			DirectDeps:   2,
			IndirectDeps: 5,
			BuildImage:   "golang:1.26-alpine",
			RuntimeImage: "gcr.io/distroless/static:nonroot",
		},
		{
			Name:         "sentiment-analyzer-v2",
			Version:      "0.1.0",
			Language:     "Go 1.26",
			KnativeKind:  "Serving",
			Type:         "Microservice",
			License:      "Apache-2.0",
			DirectDeps:   2,
			IndirectDeps: 5,
			BuildImage:   "golang:1.26-alpine",
			RuntimeImage: "gcr.io/distroless/static:nonroot",
		},
		{
			Name:         "priority-classifier",
			Version:      "0.1.0",
			Language:     "Go 1.26",
			KnativeKind:  "Serving",
			Type:         "Microservice",
			License:      "Apache-2.0",
			DirectDeps:   2,
			IndirectDeps: 5,
			BuildImage:   "golang:1.26-alpine",
			RuntimeImage: "gcr.io/distroless/static:nonroot",
		},
		{
			Name:         "alert-service",
			Version:      "0.1.0",
			Language:     "Go 1.26",
			KnativeKind:  "Serving",
			Type:         "Microservice",
			License:      "Apache-2.0",
			DirectDeps:   2,
			IndirectDeps: 5,
			BuildImage:   "golang:1.26-alpine",
			RuntimeImage: "gcr.io/distroless/static:nonroot",
		},
		{
			Name:         "dashboard-backend",
			Version:      "0.1.0",
			Language:     "Go 1.26",
			KnativeKind:  "Serving",
			Type:         "API/WebSocket",
			License:      "Apache-2.0",
			DirectDeps:   4,
			IndirectDeps: 36,
			BuildImage:   "golang:1.26-alpine",
			RuntimeImage: "gcr.io/distroless/static:nonroot",
		},
		{
			Name:         "dashboard-frontend",
			Version:      "0.1.0",
			Language:     "TypeScript/React",
			KnativeKind:  "Serving",
			Type:         "SPA",
			License:      "MIT",
			DirectDeps:   4,
			IndirectDeps: 8,
			BuildImage:   "node:22-alpine",
			RuntimeImage: "nginx:alpine",
		},
	},
	Licenses: []SBOMLicenseSummary{
		{License: "Apache License 2.0", SPDX: "Apache-2.0", Count: 23, Permissive: true},
		{License: "MIT License", SPDX: "MIT", Count: 20, Permissive: true},
		{License: "BSD 3-Clause", SPDX: "BSD-3-Clause", Count: 16, Permissive: true},
		{License: "BSD 2-Clause", SPDX: "BSD-2-Clause", Count: 2, Permissive: true},
		{License: "ISC License", SPDX: "ISC", Count: 2, Permissive: true},
	},
}

// HandleSBOM serves the SBOM data as JSON at GET /api/sbom.
func HandleSBOM(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(sbomData); err != nil {
		log.Printf("Error encoding SBOM response: %v", err)
		http.Error(w, "encode error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	if _, err := buf.WriteTo(w); err != nil {
		log.Printf("ERROR: failed to write response: %v", err)
	}
}
