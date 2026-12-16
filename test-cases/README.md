# Test cases

Real-world YAML samples used for integration tests.

## Layout

- **`inputs/`** – Sample YAML files (e.g. SUSE NeuVector Kubernetes CRDs). These are sorted by the test to verify the sorter handles real-world structure.
- **`expected/`** – (Optional) Canonical sorted output for each input. Generated with `go run ./scripts/gen_expected.go` or by running the CLI. Tests can optionally diff against these.

Files named `k8s-*` are sorted in Kubernetes mode (`-k`); all others use the default alphabetical order.

## Inputs

### NeuVector CRDs

| File | Description |
|------|-------------|
| `grp-ui-old.yaml` | NvSecurityRule (NeuVector) – older variant, Monitor mode |
| `grp-ui-new.yaml` | NvSecurityRule – newer variant, Protect mode, more rules |
| `cfgGroupsExport.yaml` | NvSecurityRule export snippet with comments |
| `cfgAdmissionRules.yaml` | NvAdmissionControlSecurityRule with deny rules |

### Kubernetes manifests (real-world K8s resources)

| File | Description |
|------|-------------|
| `k8s-configmap.yaml` | ConfigMap with `data` keys |
| `k8s-deployment.yaml` | Deployment with replicas, strategy, template, containers, probes |
| `k8s-ingress.yaml` | Ingress with rules, paths, TLS |
| `k8s-job.yaml` | Batch Job with backoff, template, command |
| `k8s-multi-document.yaml` | Helm-style stream with ServiceAccount, Service and ConfigMap, `# Source:` comments, block scalar |
| `k8s-namespace.yaml` | Namespace with labels and annotations |
| `k8s-pod.yaml` | Pod with containers, resources, tolerations |
| `k8s-pvc.yaml` | PersistentVolumeClaim with accessModes, resources, storageClass |
| `k8s-rbac.yaml` | ClusterRole and ClusterRoleBinding, root keys outside the fixed order (`rules`, `roleRef`, `subjects`) |
| `k8s-secret.yaml` | Secret with `data` and `stringData` |
| `k8s-service.yaml` | Service with selector, multiple ports |

### Other

| File | Description |
|------|-------------|
| `docker-compose.yaml` | Docker Compose stack with comments, folded scalar, flow-style list |

## Running tests

From repository root:

```bash
go test ./test-cases/...
```

To run only integration tests:

```bash
go test -run RealWorld ./test-cases/...
```

## Adding new cases

1. Add `inputs/<name>.yaml`.
2. Integration tests will pick it up automatically.
3. Optionally add `expected/<name>.yaml` for strict output comparison.
