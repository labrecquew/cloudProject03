# J3 concurrency and model verification

The local tests used Go 1.27.1 on Windows amd64. Six questions with distinct request IDs, users, topics, and expected article URLs ran in one process. The barrier measured exactly one simultaneous model call with one worker and exactly four with four workers. A separate batch returned four successful responses after one simulated HTTP 429 and one client timeout.

## Worker measurements

Five cold/warm pairs per worker count. Both HTTP fixtures waited 25 ms per call. Each cold batch made six news calls, and each warm batch made zero. Both batches made six model calls.

| Workers | Peak model calls observed | Cold median | Cold requests/s | Warm median | Warm requests/s |
| --- | ---: | ---: | ---: | ---: | ---: |
| 1 | 1 | 330.80 ms | 18.14 | 156.13 ms | 38.43 |
| 2 | 2 | 169.75 ms | 35.35 | 79.36 ms | 75.60 |
| 4 | 4 | 116.08 ms | 51.69 | 52.42 ms | 114.46 |

## Live Qwen with fixture news

On December 14, 2026, llama.cpp 1.1.1-dev (build 13145, commit efa8709c5) ran Qwen2.5-0.5B-Instruct Q4_K_M on Windows x86-64. The five planning questions passed, including three topic-only inputs. For the favorites check, Qwen selected two of three fixture stories. The first run fetched the candidates in one request and returned the fixture links for robotic arms and navigation. The repeat returned the same links from bbolt with zero news requests.

The live tests exposed a topic-only plan with a zero-day result, an explicit favorites request classified as a regular search, and an oversized ranking. The final run passed after bounding numeric fields in the model schema, preserving explicit favorite wording, and constraining the ranking length and ID range.

See [J3 Jenkins and live NewsAPI verification](J3-build-and-live.md) for the follow-up run with public NewsAPI. The native Windows race-detector attempt stopped before running tests because gcc was unavailable. Docker Desktop's Linux engine was inaccessible from the local automation session.
