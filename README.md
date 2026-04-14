# k8s-controller-series

Companion code for the blog series **"Kubernetes Controllers: From Watchers to Builders"**.
Each post ships with a self-contained, runnable example in its own top-level folder.

## Parts

| # | Title | Folder | Post |
|---|-------|--------|------|
| 1 | The Control Loop: Kubernetes' Hidden Superpower | [`part1-the-control-loop`](./part1-the-control-loop) | [`docs/post1.md`](./docs/post1.md) |

More parts will be added as the series grows.

## Prerequisites

- Go 1.22+
- A running Kubernetes cluster (kind, minikube, or Docker Desktop all work)
- `kubectl` configured to talk to that cluster

## Quick start (Part 1)

```bash
cd part1-the-control-loop
go mod tidy
make run                  # builds & runs against $HOME/.kube/config

# in another terminal:
kubectl create configmap hello --from-literal=greeting=world
kubectl get configmap hello --show-labels
# NAME    DATA   AGE   LABELS
# hello   1      3s    managed-by=configmap-controller
```

Remove the label and watch the controller put it right back:

```bash
kubectl label configmap hello managed-by-
kubectl get configmap hello --show-labels
```

## Running the tests

```bash
cd part1-the-control-loop
go test ./...
```

## Repository layout

```
.
├── docs/                       # Blog post sources
│   └── index.html              # Interactive hotel-metaphor explainer
├── part1-the-control-loop/     # Part 1 — ConfigMap controller
│   ├── cmd/configmap-controller/main.go
│   ├── deploy/manifests.yaml
│   ├── Dockerfile
│   ├── Makefile
│   └── go.mod
└── README.md
```
