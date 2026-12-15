# J4 packaging checks

- Both manifest sets rendered locally with kubectl kustomize. They contain a Service, PersistentVolumeClaim, Deployment, Job, and NetworkPolicy.
- The Go test suite and go vet passed. The application and fixture server built successfully.
- A host smoke test ran the actual CLI twice with the Kubernetes fixture batch, four workers, a real bbolt file, and a separate Go fixture process. Both runs returned six successful results. The cold run made six fixture news requests. The warm run made zero.
- Weston reported the Docker Desktop control-plane node Ready on Kubernetes v1.36.1. Node readiness verifies the cluster setup.
- The automation shell timed out at the local Kubernetes API and lacked access to Docker Desktop's Linux engine. Image creation, the two Kubernetes Jobs, and PVC reuse inside the cluster still need a run from the host terminal.

The host verification script exports the container images and collects results for the cluster runs separately from this host smoke test.
