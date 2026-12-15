package main

import (
	"bytes"
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:], os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func run(args []string, out, errOut io.Writer) error {
	return runWithInput(args, os.Stdin, out, errOut)
}

func runWithInput(args []string, in io.Reader, out, errOut io.Writer) error {
	flags := flag.NewFlagSet("cloudProject03", flag.ContinueOnError)
	flags.SetOutput(errOut)
	ask := flags.String("ask", "", "natural-language news question")
	batch := flags.String("batch", "", "JSONL question file, or - for standard input")
	planOnly := flags.Bool("plan", false, "print search plans without calling NewsAPI")
	dbPath := flags.String("db", "data/news.db", "path to the persistent article cache")
	workers := flags.Int("workers", 4, "number of concurrent batch workers (1-32)")
	dryRun := flags.Bool("dry-run", false, "validate input without calling the model")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return fmt.Errorf("%w (use -ask or -batch for natural-language input)", err)
	}
	if flags.NArg() != 0 || (*ask == "") == (*batch == "") {
		return fmt.Errorf("provide exactly one of -ask \"question\" or -batch FILE")
	}
	if *workers < 1 || *workers > 32 {
		return fmt.Errorf("workers must be between 1 and 32")
	}

	var requests []BatchRequest
	if *batch != "" {
		if *batch != "-" {
			file, err := os.Open(*batch)
			if err != nil {
				return fmt.Errorf("open batch file: %w", err)
			}
			defer file.Close()
			in = file
		}
		var err error
		requests, err = readBatch(in)
		if err != nil {
			return err
		}
	} else {
		*ask = strings.TrimSpace(*ask)
		if err := validatePrompt(*ask); err != nil {
			return err
		}
	}

	if *dryRun {
		_, err := fmt.Fprintf(out, "Dry run: %d valid question(s). No services were contacted.\n", max(len(requests), 1))
		return err
	}
	planner, err := newModelPlanner(os.Getenv("MODEL_URL"), os.Getenv("MODEL_ID"))
	if err != nil {
		return err
	}
	ctx, now := context.Background(), time.Now()
	var task batchTask
	if *planOnly {
		task = func(ctx context.Context, prompt string) (SearchPlan, *SearchResult, error) {
			plan, err := planner.interpret(ctx, prompt, now)
			return plan, nil, err
		}
	} else {
		cache, err := openCache(*dbPath)
		if err != nil {
			return err
		}
		defer cache.Close()
		client, err := configuredNewsClient(os.Getenv("NEWS_FIXTURE_URL"))
		if err != nil {
			return err
		}
		service := questionService{
			model: planner,
			news: &SearchService{
				Cache:  cache,
				Client: client,
			},
			now: now,
		}
		task = service.search
	}
	if *batch != "" {
		return processBatch(ctx, requests, *workers, task, out)
	}
	plan, result, err := task(ctx, *ask)
	if plan.Intent != "" {
		var block bytes.Buffer
		writePlan(&block, plan)
		if _, writeErr := out.Write(block.Bytes()); writeErr != nil {
			return writeErr
		}
	}
	if err != nil {
		return err
	}
	if result != nil {
		return writeResult(out, *result, time.Since(now))
	}
	return nil
}

func validatePrompt(prompt string) error {
	if prompt == "" || len(prompt) > 2000 {
		return fmt.Errorf("prompt must contain 1 to 2000 bytes")
	}
	return nil
}

func writePlan(out io.Writer, plan SearchPlan) {
	writeRequest(out, plan.SearchRequest)
	fmt.Fprintf(out, "Intent: %s\n", plan.Intent)
}

func writeRequest(out io.Writer, req SearchRequest) {
	fmt.Fprintf(out, "Topic: %s\nDays: %d | Maximum articles: %d\nUTC range: %s to %s\n",
		req.Query, req.Days, req.Limit, req.From.Format(time.RFC3339), req.To.Format(time.RFC3339))
}

func writeResult(out io.Writer, result SearchResult, elapsed time.Duration) error {
	var block bytes.Buffer
	articles := result.Articles
	fmt.Fprintf(&block, "Returned: %d | Source: %s | API calls: %d | Elapsed: %s\n", len(articles), result.Source, result.APICalls, elapsed.Round(time.Millisecond))
	fmt.Fprintf(&block, "Snapshot through: %s\n", result.SnapshotTo.Format(time.RFC3339))
	if len(articles) == 0 {
		fmt.Fprintln(&block, "No articles are available for this search. The free NewsAPI plan delays articles by 24 hours.")
	}
	for i, article := range articles {
		fmt.Fprintf(&block, "\n%d. %s\n   Source: %s | Published: %s\n   %s\n", i+1, article.Title, article.Source.Name, article.PublishedAt.Format(time.RFC3339), article.URL)
		if article.Description != "" {
			fmt.Fprintf(&block, "   %s\n", article.Description)
		}
	}
	_, err := out.Write(block.Bytes())
	return err
}

func configuredNewsClient(fixtureURL string) (NewsClient, error) {
	if fixtureURL != "" {
		local, err := newModelPlanner(fixtureURL, "")
		if err != nil {
			return NewsClient{}, fmt.Errorf("invalid NEWS_FIXTURE_URL: %w", err)
		}
		local.client.Timeout = 15 * time.Second
		return NewsClient{
			Endpoint: strings.TrimSuffix(local.endpoint, "/v1/chat/completions") + "/v2/everything",
			APIKey:   "fixture",
			HTTP:     local.client,
		}, nil
	}
	return NewsClient{
		Endpoint: "https://newsapi.org/v2/everything",
		APIKey:   strings.TrimSpace(os.Getenv("NEWS_API_KEY")),
		HTTP: &http.Client{
			Timeout:       15 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}
