# J4 Kubernetes fixture run

Windows PowerShell ran the Docker Desktop fixture workflow in namespace cloudproject03-fixture-26057ad7 on December 15, 2026. The image archive and both Job logs were inspected in the local submission directory. The source checkout was bd4ecd39b16644a455cf553ccae4a9189928a9b4.

| Job | Source | Successful requests | Fixture news calls | Workers | Elapsed |
| --- | --- | ---: | ---: | ---: | ---: |
| news-cold | API | 6 | 6 | 4 | 25 ms |
| news-warm | Database | 6 | 0 | 4 | 4 ms |

Both Jobs used the same persistent claim. The documented post-run resource command originally split the resource list at commas inside a PowerShell wrapper. Both Job logs had already been saved when the command failed. The wrapper now sends the resource list as one argument.

- App image: sha256:ad8a1b66f860c788b09880a1aeafe71832faa9618a2f26372792e4940a958aea
- Fixture image: sha256:e8194cd694686f4004740c8e237ef2f7ced568f5d211593c8b1394bc918e7424
- Image archive: cloudproject03-images.tar, 6,105,088 bytes, SHA-256 4779240A5DDCEE58D59A5D8214B619BA8C59E301A667782761E9159E9803F014
- Job times (UTC): news-cold 2026-12-15 14:38:58 to 14:39:02, news-warm 14:39:03 to 14:39:06.
- See the [live verification record](J4-kubernetes-live.md) for the real Qwen and NewsAPI run.
