# J4 Kubernetes live verification

On December 15, 2026 Docker Desktop ran the live jobs under namespace cloudproject03-live-949301b2. Both completed successfully against revision `9fda95a877e46d99508f4514b8176d0c4671699c`. The question requested two favorite robotics stories over seven calendar days. The model and public NewsAPI workflow returned the same two original URLs on both runs.

| Job | Start (UTC) | Completion (UTC) | Source | NewsAPI calls | Application elapsed |
|---|---|---|---|---:|---:|
| news-cold | 14:44:04 | 14:44:10 | API | 1 | 3.275 s |
| news-warm | 14:44:10 | 14:44:15 | Database | 0 | 534 ms |

Both jobs returned two articles. The live workload contained one question. Concurrency evidence comes from J3 and the multi-query K8s fixture run.

- Image archive: cloudproject03-images.tar, 796,447,744 bytes
- SHA-256 from the verification script: `CC5DD43E86EE0DDCBDBEB88C5806DDA73CA935A6E43C75DE9EBA80A31A8F9420`
- App image: `sha256:1ceae6cd0ae709b070f0a92a6b4b2ec19970f8d0fe642688d2301402c20e3ea8`
- Model image: `sha256:d30ba3ddce70998f6c0e2e9e0716d553cc2aad6f028c03630f1706e699238a18`

Jenkins build [#6](http://127.0.0.1:8080/job/cloudProject03/6/) started December 15 at 09:42:06 Eastern, ran 82.909 seconds, and passed 24 top-level tests on the same revision. It was triggered by an SCM change. GitHub showed `ci/jenkins: success`.

This record was checked against the saved cold and warm logs, job timestamps, image inventory, and Jenkins metadata. NetworkPolicy enforcement was not independently tested.
