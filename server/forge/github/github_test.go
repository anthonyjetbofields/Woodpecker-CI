package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/google/go-github/v53/github"
)

func TestCreateCheckRun_RetryIdempotency(t *testing.T) {
	var listCalls int
	var createCalls int
	var updateCalls int

	mux := http.NewServeMux()
	mux.HandleFunc("/repos/owner/repo/commits/123/check-runs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			listCalls++
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(github.ListCheckRunsResults{
				CheckRuns: []*github.CheckRun{
					{
						ID:         github.Int64(1),
						ExternalID: github.String("woodpecker-step-1"),
					},
				},
			})
			return
		}
	})

	mux.HandleFunc("/repos/owner/repo/check-runs", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			createCalls++
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(github.CheckRun{
				ID: github.Int64(2),
			})
			return
		}
	})

	mux.HandleFunc("/repos/owner/repo/check-runs/1", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PATCH" {
			updateCalls++
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(github.CheckRun{
				ID: github.Int64(1),
			})
			return
		}
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	ghClient := github.NewClient(server.Client())
	u, _ := url.Parse(server.URL + "/")
	ghClient.BaseURL = u

	c := &client{client: ghClient}

	opts := github.CreateCheckRunOptions{
		Name:       "build",
		ExternalID: github.String("woodpecker-step-1"),
	}

	run, err := c.CreateCheckRun(context.Background(), "owner", "repo", "123", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if run == nil {
		t.Fatalf("expected run, got nil")
	}

	if listCalls != 1 {
		t.Errorf("expected 1 list call, got %d", listCalls)
	}
	if createCalls != 0 {
		t.Errorf("expected 0 create calls, got %d", createCalls)
	}
	if updateCalls != 1 {
		t.Errorf("expected 1 update call, got %d", updateCalls)
	}
}

func TestCreateCheckRun_RateLimit(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message": "API rate limit exceeded"}`))
	})

	server := httptest.NewServer(mux)
	defer server.Close()

	ghClient := github.NewClient(server.Client())
	u, _ := url.Parse(server.URL + "/")
	ghClient.BaseURL = u

	c := &client{client: ghClient}

	opts := github.CreateCheckRunOptions{
		Name:       "build",
		ExternalID: github.String("woodpecker-step-1"),
	}

	// Should handle rate limits gracefully without returning an error that fails the build
	run, err := c.CreateCheckRun(context.Background(), "owner", "repo", "123", opts)
	if err != nil {
		t.Fatalf("expected no error on rate limit, got: %v", err)
	}
	if run != nil {
		t.Fatalf("expected nil run on rate limit, got: %v", run)
	}
}
