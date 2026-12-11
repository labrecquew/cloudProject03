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
	dbPath := flags.String("db", "data/news.db", "persistent database file")
	batch := flags.String("batch", "", "JSONL request file, or - for standard input")
	workers := flags.Int("workers", 4, "number of concurrent batch workers")
	dryRun := flags.Bool("dry-run", false, "validate the input without contacting either service")
	planOnly := flags.Bool("plan", false, "interpret one question without searching NewsAPI")
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			return nil
		}
		return fmt.Errorf("%w (use -ask or -batch for natural-language input)", err)
	}
	if flags.NArg() != 0 || (*ask == "") == (*batch == "") {
		return fmt.Errorf("provide exactly one of -ask \"a news question\" or -batch FILE")
	}
	if *workers < 1 || *workers > 32 {
		return fmt.Errorf("workers must be between 1 and 32")
	}
	if *planOnly && (*batch != "" || *dryRun) {
		return fmt.Errorf("-plan requires a single -ask question")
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
		_, err := fmt.Fprintf(out, "Dry run: %d valid question(s). No service was contacted.\n", max(1, len(requests)))
		return err
	}
	model, err := newLocalModel(os.Getenv("MODEL_URL"))
	if err != nil {
		return err
	}
	ctx := context.Background()
	now := time.Now()
	if *planOnly {
		req, intent, err := model.interpret(ctx, *ask, now)
		if err != nil {
			return err
		}
		writeRequest(out, req)
		_, err = fmt.Fprintf(out, "Intent: %s\n", intent)
		return err
	}
	cache, err := openCache(*dbPath)
	if err != nil {
		return err
	}
	defer cache.Close()
	client := NewsClient{
		HTTP:     &http.Client{Timeout: 15 * time.Second},
		Endpoint: "https://newsapi.org/v2/everything",
		APIKey:   os.Getenv("NEWS_API_KEY"),
	}
	service := &SearchService{Cache: cache, Client: client}
	handle := func(ctx context.Context, prompt string) (SearchRequest, SearchResult, error) {
		req, intent, err := model.interpret(ctx, prompt, now)
		if err != nil {
			return SearchRequest{}, SearchResult{}, err
		}
		if intent == "favorites" {
			return req, SearchResult{}, fmt.Errorf("favorite selection is not available in this milestone")
		}
		result, err := service.Search(ctx, req)
		return req, result, err
	}
	if *batch != "" {
		return processBatch(ctx, requests, *workers, handle, out)
	}
	started := time.Now()
	req, result, err := handle(ctx, *ask)
	if err != nil {
		return err
	}
	writeRequest(out, req)
	return writeResult(out, result, time.Since(started))
}

func validatePrompt(prompt string) error {
	if strings.TrimSpace(prompt) == "" || len(prompt) > 2000 {
		return fmt.Errorf("a question must contain 1 to 2000 bytes")
	}
	return nil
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
