# inventory-api

Inventory reservation and listing service.

This is one of three learning services deployed to the `apps` namespace in the
`backstage-learning` EKS cluster. It has no external database; state is held in
memory and resets when the pod restarts.

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/healthz` | Liveness probe |
| GET | `/readyz` | Readiness probe |
| GET | `/inventory` | List inventory items |
| POST | `/inventory/reserve` | Reserve inventory |

## Run locally

```sh
go test ./...
go run ./cmd/api
```

The server listens on `:8080` by default. Set `PORT` to override it.

```sh
curl -s localhost:8080/healthz
curl -s localhost:8080/inventory
curl -s -X POST localhost:8080/inventory/reserve \
  -H 'Content-Type: application/json' \
  -d '{"sku":"sku-001","quantity":2}'
```

## Build and publish

The CI workflow runs `gofmt`, `go vet`, `go test -race`, and a container build.
The publish workflow runs on pushes to `main`, assumes the
`github-actions-ecr-publisher` role through GitHub OIDC, and pushes an immutable
`${GITHUB_SHA}` tag to:

```text
688461688242.dkr.ecr.us-east-1.amazonaws.com/inventory-api
```

Set the repository variable `AWS_ROLE_ARN` to the Terraform output
`github_actions_role_arn` before running the publish workflow.

## Kubernetes

`deploy/` is a Kustomize base for namespace `apps`:

```sh
kubectl kustomize deploy/
```

The namespace itself is owned by the GitOps setup, not by this repository.
Replace the `newTag` in `deploy/kustomization.yaml` with the first published
SHA before handing the manifests to ArgoCD.

## Catalog

`catalog-info.yaml` registers the Component `inventory-api` under the `commerce`
System. It expects the GitHub repository `rehandwi03/inventory-api` and the ArgoCD
Application `inventory-api`.
