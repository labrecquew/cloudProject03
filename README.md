# MSCS 621 Cloud Computing Project 3

The app builds on Project 1 revision `a8b33662c395073ddc51d0dadf82428f12f46545`. A local language model translates each question into a topic, UTC date window, article limit, and intent. Go validates the plan, then searches the bbolt cache or NewsAPI. For favorites, the app asks the model to rank candidate headlines and returns the original matching article records.

## Try the interface

```powershell
go test -count=1 -v ./...
go run . -ask "Give me two robotics articles from the last two days." -dry-run
go run . -batch testdata/questions.jsonl -workers 4 -dry-run
```

The batch format is one JSON object per line with `id`, `user`, and `prompt`. A dry run checks the entire input without contacting any service. For a search or plan, start an OpenAI-compatible llama.cpp server with [Qwen2.5-0.5B-Instruct Q4_K_M](https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF) and then omit `-dry-run`:

```powershell
llama-server --model .\qwen2.5-0.5b-instruct-q4_k_m.gguf --alias qwen2.5-0.5b-instruct-q4_k_m --host 127.0.0.1 --port 8081 --parallel 4 --ctx-size 16384
```

`MODEL_URL` defaults to `http://127.0.0.1:8081` and `MODEL_ID` defaults to `qwen2.5-0.5b-instruct-q4_k_m`. Automated tests use local HTTP fixtures. Batch results retain the input ID and user and can arrive out of order.

```powershell
go run . -ask "Give me two robotics articles from the last two days." -plan
go run . -ask "Give me two robotics articles from the last two days."
go run . -ask "What are your three favorite space exploration stories from the last two days?"
```

Set `NEWS_API_KEY` in the shell that runs the application for cache misses. `-plan` contacts the model and previews the search without opening the cache or sending a NewsAPI request. `-db` changes the bbolt path from `data/news.db`.

A favorites request fetches up to twice the requested count, with a minimum candidate limit of five and a maximum of 20. The model receives candidate headline text and numeric IDs. Go validates the selected IDs, restores the original article records and honors the requested display limit. Covered searches can reuse the same candidate pool with zero NewsAPI calls. Each favorites request ranks its candidates. An invalid ranking returns an error for that request.

Two days means today and yesterday in UTC. The model instructions use one day and five articles for unspecified values. Go validates 1–30 calendar days and 1–20 articles. Use relative date windows ending today.

## J3 concurrency checks

```powershell
go test -count=1 -v -run '^TestJ3(ConcurrentModelRequests|RequestFailureIsolation|WorkerMeasurements)$'
```

The overlap test holds requests at a barrier inside an HTTP model fixture until all configured workers have arrived. The six requests carry distinct user and request IDs and return distinct article URLs. The failure-isolation test makes one model call time out and another return HTTP 429. The four other requests must still complete.

The timing test runs five cold/warm pairs with 1, 2, and 4 workers. Both HTTP fixtures add 25 ms per request. Each cold trial starts with a fresh database. Its warm trial repeats the same six questions. The test reports median batch time, requests per second, in-flight model requests, and NewsAPI counts. The measurements describe this fixture workload.

Run `go test -race -count=1 ./...` on a Go runner with a compatible C compiler. On Windows with Docker Desktop running Linux containers, the existing Dockerfile also runs the race suite:

```powershell
docker build --no-cache --progress=plain -t cloudproject03:j3-race .
```

To exercise the real model against fixture news, start llama.cpp as above, then run:

```powershell
$env:PROJECT3_LIVE_MODEL_TEST = '1'
go test -count=1 -timeout 2m -v -run '^TestJ3LiveModelWithFixtureNews$'
Remove-Item Env:PROJECT3_LIVE_MODEL_TEST
```

Run a live NewsAPI cache check with your key in `NEWS_API_KEY`. Execute the same favorites question twice with the same fresh `-db` path and compare the source and API call counts. The second query should use the database while its UTC window and candidate coverage still match.

## J4 on Docker Desktop Kubernetes

In Docker Desktop, create a kubeadm cluster. Use a Linux container engine and the `docker-desktop` context. The verification script creates a new namespace for each run, so the cold Job starts with a fresh persistent volume.

```powershell
kubectl --context docker-desktop get nodes
.\kubernetes\Verify.ps1 -Mode fixture
```

The script builds the app and fixture images and exports both. It starts a fixture Deployment behind the `model` Service, then submits two sequential Jobs with four Go workers. Both Jobs mount the same PVC at `/data`. The smoke test expects six successful results per Job, six fixture news calls on the cold run and zero on the warm run.

For a live run, use the GGUF file already used in J3. The script prompts for the NewsAPI key after building the images and creates a Kubernetes Secret in that run's namespace.

```powershell
.\kubernetes\Verify.ps1 -Mode live -ModelPath "$HOME\Downloads\qwen2.5-0.5b-instruct-q4_k_m.gguf"
```

The live model uses llama.cpp's documented CPU server image and the provided local weights. It starts in offline mode and receives no NewsAPI key. The included egress-deny policy isolates the model on clusters with a network plugin that enforces NetworkPolicy. Check the cluster's enforcement separately before treating that policy as proof of network isolation. The Go Job makes the NewsAPI calls.

Each run writes image IDs, image archives and their checksums, resource status, Job timestamps, and both Job logs to the ignored `submission/` directory. The output prints the exact path. The images use local tags and `imagePullPolicy: Never`. To reuse the resulting images on the same kind of local cluster, load the archive with `docker load -i <path-to-cloudproject03-images.tar>`.

Reference: [Docker Desktop Kubernetes](https://docs.docker.com/desktop/use-desktop/kubernetes/), [Kubernetes Jobs](https://kubernetes.io/docs/concepts/workloads/controllers/job/), [Kubernetes NetworkPolicy](https://kubernetes.io/docs/concepts/services-networking/network-policies/), and [llama.cpp container images](https://github.com/ggml-org/llama.cpp/blob/master/docs/docker.md).

## Jenkins

Create a Pipeline job using **Pipeline script from SCM**, choose **Git**, and set the repository to https://github.com/labrecquew/cloudProject03.git, the branch to `*/main`, and the script path to `Jenkinsfile`. Use a Jenkins agent with Git and Go 1.27.1. The Pipeline publishes commit statuses using the Jenkins secret-text credential `github-project3-status`.

Select **Build Now** for the first checkout. Afterward the job polls GitHub for new revisions. Push one phase at a time and record the build number, timestamp, commit SHA, and result before pushing the next.

- [J0 original baseline](evidence/J0-baseline.md)
- [J1 natural-language planning build](evidence/J1-build.md)
- [J2 article retrieval and ranking build](evidence/J2-build.md)
- [J3 Jenkins and live results](evidence/J3-build-and-live.md)
- [Automatic Jenkins build #2 and GitHub status verification](evidence/CI-status.md)

## Course credit

R. O. Topaloglu, “Project 1” and “Project 3,” MSCS 621 Cloud Computing, Marist University, Fall 2026.
