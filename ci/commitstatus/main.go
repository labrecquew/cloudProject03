// Command commitstatus publishes a result for the Jenkins checkout.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"regexp"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: commitstatus pending|success|failure|error")
		os.Exit(1)
	}
	if err := publish(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("GitHub accepted Jenkins status %q.\n", os.Args[1])
}

func publish(state string) error {
	switch state {
	case "pending", "success", "failure", "error":
	default:
		return fmt.Errorf("unexpected status %q", state)
	}
	sha := os.Getenv("PROJECT3_COMMIT")
	if !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(sha) {
		return fmt.Errorf("PROJECT3_COMMIT must contain a full commit SHA")
	}
	token := os.Getenv("PROJECT3_STATUS_TOKEN")
	if token == "" {
		return fmt.Errorf("Jenkins credential github-project3-status is required")
	}
	payload, err := json.Marshal(map[string]string{
		"state":       state,
		"context":     "ci/jenkins",
		"description": fmt.Sprintf("Jenkins build #%s: %s", os.Getenv("BUILD_NUMBER"), state),
	})
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	const endpoint = "https://api.github.com/repos/labrecquew/cloudProject03/statuses/"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+sha, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")

	client := http.Client{
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("post GitHub commit status: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("post GitHub commit status: HTTP %d", resp.StatusCode)
	}
	return nil
}
