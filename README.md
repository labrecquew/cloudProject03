# Cloud Computing Project 3

Weston LaBrecque · MSCS 621 Cloud Computing · Marist University · Fall 2026

This Go command-line app turns a natural-language question into a NewsAPI search. It builds on [Project 1 at `a8b3366`](https://github.com/labrecquew/cloudProject01/tree/a8b33662c395073ddc51d0dadf82428f12f46545) and reuses its persistent bbolt cache and worker pool.

## Natural-language news search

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
.\cloudProject03.exe -ask "Give me two favorite robotics articles from the last two days"
```

`-plan` contacts the local model only. A search that misses the cache requires a `NEWS_API_KEY` environment variable in the Go app's terminal. The model has no tools or NewsAPI credentials. The Go app validates the model output and calls NewsAPI itself. Search windows use UTC calendar days, including today.

For favorites, the Go app retrieves up to twice the requested number of articles, with a minimum retrieval limit of five and a maximum of twenty. It gives the model temporary IDs, titles, and short descriptions. The model ranks IDs by topic relevance, and Go uses those IDs to return the original article records and links. A warm cache can serve the same candidate pool without another NewsAPI call. The model still interprets and ranks each request.

Run the optional local model integration test while llama.cpp is running. This test uses a fixture server for news.

```powershell
$env:PROJECT3_LIVE_MODEL_TEST = "1"
go test -count=1 -v -run '^TestOfflineModelFavorites$'
Remove-Item Env:PROJECT3_LIVE_MODEL_TEST
```

Jenkins build #2 passed the 18-test Project 1 baseline. Build #3 passed all 22 J1 tests and `go vet`, then compiled the executable. A separate J2 Jenkins run passed 24 deterministic tests, ran `go vet`, and built the app.

On December 11, 2026, the live NewsAPI check returned two articles for a seven-day robotics search in one API call. The repeat returned the same article links from bbolt with zero additional calls. A separate test ran Qwen offline with a fixture news server and verified favorite selection on both cold and warm cache paths.

Course briefs: R. O. Topaloglu, “Project 1” and “Project 3,” MSCS 621 Cloud Computing, Marist University, Fall 2026.
