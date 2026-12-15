# Test coverage

| Check | Evidence |
|---|---|
| T01 Natural language | [Planner HTTP and UTC tests](../planner_test.go) and [live Qwen cases](../live_model_test.go). |
| T02 Defaults and clarification | Topic-only defaults verified with live Qwen. The planner tests cover a clarification response and the worker tests cover invalid input. Exact phrase coverage for every unsupported time range was not measured. |
| T03 Favorite selection | [Search integration](../search_test.go) checks original URL mapping, warm reranking, and duplicate rejection. The code also rejects unknown IDs. |
| T04–T05 Reuse and expansion | [Cache tests](../cache_test.go) and [search integration](../search_test.go) cover persistent reuse, a larger candidate limit, broader date coverage and zero-call repeats. |
| T06 Concurrent users | [Barrier and result correlation test](../concurrency_test.go), [raw measurements](J3-test-output.txt), and [Jenkins build 5](jenkins/build-5.txt). |
| T07 Failure isolation | [Timeout/429 test](../concurrency_test.go) and one-worker overlap control. The author reported a successful Linux race build. |
| T08 Invalid plans and batches | [Model field tests](../planner_test.go), [worker input tests](../workers_test.go), and [invalid batch sample](../testdata/invalid-questions.jsonl). |
| T09 NewsAPI edge cases | [HTTP fixture tests](../news_test.go) cover pagination, duplicate filtering, a later-page failure, and malformed responses. The model-timeout test is separate. |
| T10 Kubernetes persistence | [Fixture logs](kubernetes/fixture/) and [live logs](kubernetes/live/) show successful cold and warm Jobs in the same namespace. |
| T11 Live integration | [Live host smoke](J3-build-and-live.md), [J3 Qwen test](J3-test-output.txt), and [live cluster evidence](J4-kubernetes-live.md). |
| T12 Clean reproduction | [J5 archive replay passed from a clean extraction](J5-kubernetes-verification.md). Both Jobs returned six results, and the warm Job made zero fixture news calls. |
