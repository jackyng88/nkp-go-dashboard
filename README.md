# NKP Go Dashboard

A simple, visual, containerized web application written in Go, designed to be
deployed on Kubernetes and managed with **Nutanix Kubernetes Platform (NKP)**
projects and continuous delivery (GitOps/Flux).

## Features

- Go HTTP server using only the standard library
- Embedded HTML/CSS/JS dashboard with live metrics (uptime, requests, goroutines, memory)
- JSON status API (`/api/status`) and health probes (`/healthz`, `/readyz`)
- Multi-stage Docker build (distroless, non-root)
- Kustomize base + dev/prod overlays
- Flux GitOps manifests (GitRepository + Kustomization)
- NKP workspace/project + project-scoped CD manifests
- GitHub Actions CI (test + build/push to GHCR)

## Run locally

```bash
go run ./cmd/server
# open http://localhost:8080
```

## Build container

```bash
make docker-build
```

## Kubernetes / Kustomize

```bash
kubectl kustomize k8s/overlays/dev
kubectl kustomize k8s/overlays/prod
```

Apply directly:

```bash
kubectl apply -k k8s/overlays/prod
```

## NKP projects / continuous delivery

This repository follows the layout NKP's Flux-based projects/CD workflow expects:

```
.
├── k8s/
│   ├── base/                 # Deployment, Service, Ingress
│   └── overlays/{dev,prod}/  # Kustomize overlays per environment
├── flux/                     # GitRepository + Kustomization (cluster-level CD)
└── nkp/                      # Workspace, Project, project-scoped CD manifests
```

Typical flow on NKP:

1. Create a workspace and project (see `nkp/workspace.yaml`, `nkp/project.yaml`).
2. Register this repo as a Flux `GitRepository` (see `nkp/project-gitrepository.yaml`).
3. Create a Flux `Kustomization` pointing at `./k8s/overlays/prod`
   (see `nkp/project-kustomization.yaml`).
4. Flux reconciles the manifests into the project namespaces on the targeted
   workload clusters.

For a full GitOps bootstrap, apply `flux/gitrepository.yaml` and
`flux/kustomization.yaml` on the management (or workload) cluster.

## Endpoints

| Path          | Description            |
|---------------|------------------------|
| `/`           | Visual dashboard       |
| `/api/status` | JSON metrics           |
| `/healthz`    | Liveness probe         |
| `/readyz`     | Readiness probe        |

## License

MIT
EOF