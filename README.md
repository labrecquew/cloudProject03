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

## Jenkins

Create a Pipeline job using **Pipeline script from SCM**, choose **Git**, and set the repository to https://github.com/labrecquew/cloudProject03.git, the branch to `*/main`, and the script path to `Jenkinsfile`. Use a Jenkins agent with Git and Go 1.27.1. The Pipeline publishes commit statuses using the Jenkins secret-text credential `github-project3-status`.

Select **Build Now** for the first checkout. Afterward the job polls GitHub for new revisions. Push one phase at a time and record the build number, timestamp, commit SHA, and result before pushing the next.

- [J0 original baseline](evidence/J0-baseline.md)
- [J1 natural-language planning build](evidence/J1-build.md)
- [Automatic Jenkins build #2 and GitHub status verification](evidence/CI-status.md)

## Course credit

R. O. Topaloglu, “Project 1” and “Project 3,” MSCS 621 Cloud Computing, Marist University, Fall 2026.
