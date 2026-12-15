# cloudProject03

Weston LaBrecque · MSCS 621 Cloud Computing · Fall 2026 · Marist University

## Project overview

This Go application turns natural-language questions into news searches. It extends the Project 1 CLI and bbolt cache from revision `a8b3366` [1], [2]. The original structured request `-query robotics -days 7 -limit 2` becomes `-ask "What are your two favorite robotics stories from the last 7 days?"`. Users can send a single question or a JSONL batch with a request ID and user on each line.

## Try your own question

Run the following steps in Windows PowerShell with Go 1.27.1 installed. To try a prompt in the CLI, start the local Qwen server and open the project folder in a second window. A NewsAPI key is needed when fetching live articles.

### 1. Start Qwen

Download and extract the Windows x64 CPU build of [llama.cpp b13145](https://github.com/ggml-org/llama.cpp/releases/tag/b13145). Download [qwen2.5-0.5b-instruct-q4_k_m.gguf](https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/blob/main/qwen2.5-0.5b-instruct-q4_k_m.gguf) into the folder containing `llama-server.exe`. Open PowerShell in that folder and keep the server window open.

```powershell
.\llama-server.exe --model .\qwen2.5-0.5b-instruct-q4_k_m.gguf --alias qwen2.5-0.5b-instruct-q4_k_m --host 127.0.0.1 --port 8081 --ctx-size 8192 --parallel 2 --offline
```

### 2. Enter your question

In a second PowerShell window, open the repository or the extracted `cloudProject03` folder containing `go.mod`. Type your question when prompted. The `-ask` flag passes the entire sentence to the application. Use `-plan` to preview Qwen's interpretation before calling NewsAPI.

```powershell
$question = Read-Host 'Ask a question about recent news'
go run . -ask $question -plan
```

Try **“Get me three articles about Avengers Doomsday from the last 14 days.”** Look for the topic, `Days: 14`, and `Maximum articles: 3`. To try the ranking feature, ask **“What are your two favorite robotics stories from the last seven days?”** and look for `Intent: favorites`.

Include a topic, an article count, and a recent time range. Without a time range, the app searches the current UTC date. The free NewsAPI plan delays articles by 24 hours, so asking for **7 or 14 days** gives the search a wider window [5]. Use “favorite” to rank the retrieved headlines by relevance.

### 3. Fetch and read the articles

Enter your own NewsAPI key at the hidden prompt in the same PowerShell window and run the question again without `-plan`.

```powershell
$key = Read-Host 'Enter your NewsAPI key' -AsSecureString
try {
    $env:NEWS_API_KEY = [System.Net.NetworkCredential]::new('', $key).Password
    go run . -ask $question
} finally {
    Remove-Item Env:NEWS_API_KEY -ErrorAction SilentlyContinue
    $key.Dispose()
}
```

Qwen interprets the sentence. The Go app validates the plan and retrieves news through NewsAPI or the saved database. Each result shows the headline, publisher, publication time, and original link. `Source: API` means the app fetched live articles. Repeating the same covered question on the same UTC day with the same local database can show `Source: Database | API calls: 0`, meaning the app reused the saved articles. To ask something else, repeat step 2 and run step 3 with the new question.

## Design/Architecture

- **Question planning.** Qwen2.5-0.5B-Instruct Q4_K_M runs locally through llama.cpp [3], [4]. The small model fits CPU-only execution. It proposes a topic, date window, count, and search or favorites intent. Go validates the plan and calculates the date range. Seven calendar days means today plus the previous six UTC dates. The app caps requests at 30 days and 20 articles.
- **News search and favorites.** Go searches NewsAPI's Everything endpoint [5], handles pagination, filters by published time, and removes duplicate URLs. For favorites, it fetches candidates with a limit of twice the requested count, bounded between five and 20. Qwen ranks supplied headlines by ID. Go validates the IDs and restores the original URLs and metadata. A request for two favorites can fetch up to five candidates and displays up to two.
- **Cache.** The embedded bbolt database [6] stores articles and the date-window and count coverage of completed searches. Covered requests reuse a previous snapshot. Larger requests can fetch additional coverage. Topic-and-date locks prevent concurrent misses for the same topic and day from making duplicate requests. One Go process owns the database during a run.
- **Concurrency.** Four workers take batch requests from a buffered Go channel by default. The effective worker count bounds both queue buffers. Each worker interprets and retrieves its own question while one collector writes complete result blocks. Request IDs and users stay attached even when results finish out of order. An individual error leaves the other requests running.
- **Kubernetes.** A Job fits a batch that runs to completion [7]. Sequential Jobs use the same persistent volume so the cache survives pod replacement. A separate Deployment runs the model behind a ClusterIP Service. llama.cpp starts offline and receives no NewsAPI credential. The Go Job reads the NewsAPI key from a Kubernetes Secret.
- **Jenkins.** The versioned Jenkinsfile [8] checks out an exact revision, runs tests and vet, builds and archives the binary, and posts the result against that revision on GitHub.

## Repository overview

| Path | Contents |
|---|---|
| [`main.go`](main.go), [`request.go`](request.go), [`workers.go`](workers.go) | CLI, UTC request windows, batch worker pool and output |
| [`planner.go`](planner.go), [`search.go`](search.go) | Model prompts and validation, search orchestration and favorites |
| [`news.go`](news.go), [`cache.go`](cache.go) | NewsAPI client and persistent bbolt cache |
| [`go.mod`](go.mod), [`go.sum`](go.sum), `*_test.go`, [`testdata/`](testdata/) | Go dependencies, tests and example requests |
| [`Dockerfile`](Dockerfile), [`cmd/fixture/`](cmd/fixture/), [`kubernetes/`](kubernetes/) | Container builds, fixture provider, deployment manifests and verification script |
| [`Jenkinsfile`](Jenkinsfile), [`ci/commitstatus/`](ci/commitstatus/) | Jenkins pipeline and GitHub status reporter |
| [`evidence/`](evidence/) | Build logs and measured results |

## Build and run tests

```powershell
go test -count=1 -v ./...
go vet ./...
go build -o bin/cloudproject03.exe .
go run . -batch testdata/questions.jsonl -dry-run
```

With Qwen running and `NEWS_API_KEY` set, you can run multiple questions at once with `go run . -batch testdata/questions.jsonl -workers 4`. Each line of the batch file specifies a request ID, user, and question. The default cache is `data/news.db`. `MODEL_URL` and `MODEL_ID` override the localhost server address and model alias.

## Run on Kubernetes

Start a single-node Docker Desktop Kubernetes cluster, then run these commands from the extracted submission or checkout:

```powershell
kubectl --context docker-desktop get nodes
.\kubernetes\Verify.ps1 -Mode fixture -ImageArchive .\artifacts\fixture-images.tar
```

The fixture script runs two Jobs against the same persistent volume in a fresh namespace. Expect six successful requests on each Job, with six upstream fixture calls on the first run and zero when the same questions are repeated. The script saves logs, Job timestamps, and image metadata under `submission/`. Omit `-ImageArchive` to build locally.

For a public NewsAPI check, use the live image archive, if supplied. The script prompts for the key locally.

```powershell
.\kubernetes\Verify.ps1 -Mode live -ImageArchive .\artifacts\live-images.tar
```

To build the live images instead, run `.\kubernetes\Verify.ps1 -Mode live -ModelPath <path-to-GGUF>`.

## Testing and results

The [Jenkins build index](evidence/Jenkins.md) links to the console output, exact commit, and UTC start time for all six builds. Build 1 ran the original Project 1 code before implementation. Build 6 passed 24 top-level tests on the J4 revision. The J5 Jenkins run is pending review and push.

The Go suite checks plan validation, date and count coverage, pagination, ranking errors and isolation between users. See the [test coverage index](evidence/Test-coverage.md) for inputs and checks. A model-handler barrier measured a peak of four simultaneous requests with four workers and one with one worker. Four users still received results when one model call timed out and another returned HTTP 429. The J3 Docker build reported by the author passed. Its Dockerfile runs the race detector before building the executable [9]. [J3 test evidence](evidence/J3-local.md)

| Workers | Peak model calls | First-run median | First-run req/s | Repeat median | Repeat req/s |
|---:|---:|---:|---:|---:|---:|
| 1 | 1 | 330.80 ms | 18.14 | 156.13 ms | 38.43 |
| 2 | 2 | 169.75 ms | 35.35 | 79.36 ms | 75.60 |
| 4 | 4 | 116.08 ms | 51.69 | 52.42 ms | 114.46 |

Each median covers five six-request batches. The HTTP fixtures each introduce 25 ms of delay per request. Repeating the same batches made zero news calls. These timings describe the fixture workload.

| Kubernetes run | Completed workload per Job | First-run news calls | Repeat news calls | First-run / repeat elapsed |
|---|---|---:|---:|---|
| Fixture | Six user requests | 6 | 0 | 25 ms / 4 ms |
| Live | One user request, two articles | 1 | 0 | 3.275 s / 534 ms |

Both live Jobs returned the same original links. The [fixture record](evidence/J4-kubernetes-fixture.md) and [live record](evidence/J4-kubernetes-live.md) include Job timestamps, image IDs, and archive hashes. The [fixture logs](evidence/kubernetes/fixture/) and [live logs](evidence/kubernetes/live/) include both Job outputs.

Live testing exposed a topic-only plan with a zero-day result and a ranking that selected too many articles. The final tests passed after the schema enforced bounds and Go retained checks on the selected IDs. The [J5 replay](evidence/J5-kubernetes-verification.md) loaded the submitted fixture image archive from a clean extraction. Both Jobs passed with six successful requests each and fixture news calls dropping from six to zero. Ranking was checked on examples, and enforcement of the included model egress policy was not independently tested [10].

## AI assistance

**Tool:** ChatGPT and OpenAI Codex desktop app

**Model:** Astra for planning and Sol for implementation

I used the RIC prompt below to guide the project and worked back and forth with Codex to finish the assignment. I reviewed design choices, ran the app, and shared test results and Jenkins, Docker, and Kubernetes errors. Codex helped implement the features, troubleshoot the deployment, and draft the documentation. The prompt below summarizes the initial request.

**Role:** Act as a Go and cloud computing mentor. Explain design choices and ask questions that check my understanding as we work.

**Instructions:** Use the assignment as the main guide. Ask for my input on design choices before writing an iterative plan with clear Git commit points. Help me implement and test each required feature, verify simultaneous news requests and cache reuse, and deploy the finished app on Kubernetes. Keep the design simple and prioritize the assignment requirements.

**Context:** `cloudProject03` extends my Project 1 Go news-search application. Users ask questions in plain English. A local Qwen2.5-0.5B-Instruct Q4_K_M model interprets the questions and ranks candidate headlines. The app uses NewsAPI, bbolt caching, and goroutines and channels for concurrent requests. Jenkins runs the tests, and Kubernetes runs the application.

## References

[1] R. O. Topaloglu, “Project 1” and “Project 3,” MSCS 621 Cloud Computing assignment briefs, Marist University, Fall 2026.

[2] W. LaBrecque, “cloudProject01,” GitHub, rev. a8b3366, 2026. [Online]. Available: <https://github.com/labrecquew/cloudProject01/tree/a8b33662c395073ddc51d0dadf82428f12f46545>.

[3] A. Yang *et al*., “Qwen2.5 Technical Report,” *arXiv preprint* arXiv:2412.15115, 2024. [Online]. Available: <https://arxiv.org/abs/2412.15115>.

[4] ggml-org, “llama.cpp server,” GitHub. [Online]. Available: <https://github.com/ggml-org/llama.cpp/blob/master/tools/server/README.md>. [Accessed: Dec. 15, 2026].

[5] News API, “Everything,” *News API Documentation*. [Online]. Available: <https://newsapi.org/docs/endpoints/everything>. [Accessed: Dec. 15, 2026].

[6] etcd-io, “bbolt,” GitHub. [Online]. Available: <https://github.com/etcd-io/bbolt>. [Accessed: Dec. 15, 2026].

[7] Kubernetes Authors, “Jobs,” *Kubernetes Documentation*. [Online]. Available: <https://kubernetes.io/docs/concepts/workloads/controllers/job/>. [Accessed: Dec. 15, 2026].

[8] Jenkins Project, “Using a Jenkinsfile,” *Jenkins User Handbook*. [Online]. Available: <https://www.jenkins.io/doc/book/pipeline/jenkinsfile/>. [Accessed: Dec. 15, 2026].

[9] The Go Authors, “Data Race Detector,” *Go Documentation*. [Online]. Available: <https://go.dev/doc/articles/race_detector>. [Accessed: Dec. 15, 2026].

[10] Kubernetes Authors, “Network Policies,” *Kubernetes Documentation*. [Online]. Available: <https://kubernetes.io/docs/concepts/services-networking/network-policies/>. [Accessed: Dec. 15, 2026].
