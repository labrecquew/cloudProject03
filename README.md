# Cloud Computing Project 3

Weston LaBrecque · MSCS 621 Cloud Computing · Marist University · Fall 2026

This Go command-line app turns a natural-language question into a NewsAPI search. It builds on [Project 1 at `a8b3366`](https://github.com/labrecquew/cloudProject01/tree/a8b33662c395073ddc51d0dadf82428f12f46545) and reuses its persistent bbolt cache and worker pool.

## J1 · Natural-language search

Build and run the tests with Go 1.27.1.

```powershell
go test -count=1 -v ./...
go vet ./...
go build -o cloudProject03.exe .
.\cloudProject03.exe -batch testdata/questions.jsonl -dry-run
```

For inference, download the [Qwen2.5-0.5B-Instruct Q4_K_M GGUF](https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/blob/main/qwen2.5-0.5b-instruct-q4_k_m.gguf) and run [llama.cpp b13145](https://github.com/ggml-org/llama.cpp/releases/tag/b13145) offline.

```powershell
llama-server --model .\qwen2.5-0.5b-instruct-q4_k_m.gguf --alias qwen2.5-0.5b-instruct-q4_k_m --host 127.0.0.1 --port 8081 --ctx-size 4096 --parallel 2 --threads 4 --offline --no-webui
```

In a second terminal, preview the model's interpretation or run a batch search.

```powershell
.\cloudProject03.exe -ask "Give me two robotics articles from the last two days" -plan
.\cloudProject03.exe -batch testdata/questions.jsonl -workers 4
```

`-plan` contacts the local model only. A search that misses the cache requires a `NEWS_API_KEY` environment variable in the Go app's terminal. The model has no tools or NewsAPI credentials. The Go app validates the model output and calls NewsAPI itself. Search windows use UTC calendar days, including today. The model recognizes favorite requests in J1. Selecting favorites and deploying to Kubernetes are later milestones.

Jenkins build #2 passed the 18-test Project 1 baseline. Build #3 passed all 22 J1 tests and `go vet`, then compiled the executable.

Course briefs: R. O. Topaloglu, “Project 1” and “Project 3,” MSCS 621 Cloud Computing, Marist University, Fall 2026.
