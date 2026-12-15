# J3 Jenkins and live NewsAPI verification

Jenkins build #5 started December 14, 2026 at 16:08:09 Eastern (21:08:09 UTC) after an SCM change. It checked out `ee0d7a5fa504188bc65d5bf4063aac7802653de4` and finished successfully in 38.432 seconds. The console shows Go 1.27.1 on Windows amd64 and 24 passing top-level tests. GitHub confirmed `ci/jenkins: success`.

- [Jenkins build #5](http://127.0.0.1:8080/job/cloudProject03/5/)
- [GitHub commit](https://github.com/labrecquew/cloudProject03/commit/ee0d7a5fa504188bc65d5bf4063aac7802653de4)

## Live end-to-end smoke test

Weston ran the live favorites query against public NewsAPI on December 15, 2026 and supplied the console output. The parsed plan was robotics, seven calendar days, two articles, and favorites intent.

| Run | Query end (UTC) | Source | Articles | NewsAPI calls | Elapsed |
| --- | --- | --- | ---: | ---: | ---: |
| Fresh cache | 14:25:25 | API | 2 | 1 | 2.137 s |
| Repeat | 14:25:28 | Database | 2 | 0 | 761 ms |

Both runs returned the same links in the same order and shared the original snapshot timestamp, `2026-12-15T14:25:25Z`. The original UTC window began `2026-12-09T00:00:00Z`.

1. [Meet Q5D: The British robotics startup selling to the US Army before its own military](https://biztoc.com/x/ee6d1a156b1b94f0)
2. [Safety prioritization shapes locomotor adaptation and performance](https://journals.plos.org/plosbiology/article?id=10.1371/journal.pbio.3003708)

This smoke test verifies retrieval, selected links, and reuse of the saved snapshot. The second result focuses on human locomotion and is a weaker topical match.

Weston reported that the Linux Docker build finished successfully on December 15, 2026. The J3 Dockerfile runs the race suite before it builds the executable. The full Docker console was not supplied.
