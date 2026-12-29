package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestFetchTelemetrySuccessAndFilters(t *testing.T) {
	fixedTime := time.Date(2026, 12, 28, 4, 17, 0, 0, time.UTC)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("expected POST, got %s", r.Method)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("unexpected Authorization header: %q", got)
		}

		var body graphQLRequest
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if body.Variables["login"] != "snyper103" {
			t.Errorf("expected login snyper103, got %v", body.Variables["login"])
		}

		type day struct {
			ContributionCount int `json:"contributionCount"`
		}
		type week struct {
			ContributionDays []day `json:"contributionDays"`
		}
		weeks := make([]week, 54)
		for i := range weeks {
			weeks[i] = week{ContributionDays: []day{{ContributionCount: i}}}
		}

		resp := map[string]any{
			"data": map[string]any{
				"user": map[string]any{
					"login": "snyper103",
					"contributionsCollection": map[string]any{
						"contributionCalendar": map[string]any{
							"totalContributions": 1431,
							"weeks":              weeks,
						},
					},
					"repositories": map[string]any{
						"totalCount": 3,
						"nodes": []map[string]any{
							{
								"isArchived":     false,
								"stargazerCount": 15,
								"languages": map[string]any{
									"edges": []map[string]any{
										{"size": 5000, "node": map[string]any{"name": "Go", "color": "#00ADD8"}},
										{"size": 2500, "node": map[string]any{"name": "Java", "color": "#b07219"}},
										{"size": 1000, "node": map[string]any{"name": "Python", "color": "invalid"}},
										{"size": 9000, "node": map[string]any{"name": "C#", "color": "#178600"}},
									},
								},
							},
							{
								"isArchived":     false,
								"stargazerCount": 5,
								"languages": map[string]any{
									"edges": []map[string]any{
										{"size": 800, "node": map[string]any{"name": "Kotlin", "color": "#A97BFF"}},
										{"size": 400, "node": map[string]any{"name": "Shell", "color": "#89e051"}},
										{"size": 300, "node": map[string]any{"name": "Makefile", "color": "#427819"}},
									},
								},
							},
							{
								"isArchived":     true,
								"stargazerCount": 99,
								"languages": map[string]any{
									"edges": []map[string]any{
										{"size": 99999, "node": map[string]any{"name": "MATLAB", "color": "#e16737"}},
									},
								},
							},
						},
					},
				},
			},
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	client := NewClient(
		"test-token",
		WithEndpoint(srv.URL),
		WithHTTPClient(srv.Client()),
		WithClock(func() time.Time { return fixedTime }),
		WithExcludeLanguages([]string{"c#"}),
	)

	got, err := client.FetchTelemetry(context.Background(), "snyper103")
	if err != nil {
		t.Fatalf("FetchTelemetry returned unexpected error: %v", err)
	}

	if got.Username != "snyper103" {
		t.Errorf("Username = %q, want snyper103", got.Username)
	}
	if !got.GeneratedAt.Equal(fixedTime) {
		t.Errorf("GeneratedAt = %v, want %v", got.GeneratedAt, fixedTime)
	}
	if got.TotalContributions != 1431 {
		t.Errorf("TotalContributions = %d, want 1431", got.TotalContributions)
	}
	if got.PublicRepos != 2 || got.TotalStars != 20 {
		t.Errorf("PublicRepos/TotalStars = %d/%d, want 2/20 (archived excluded)", got.PublicRepos, got.TotalStars)
	}
	if len(got.WeeklyCounts) != 52 {
		t.Fatalf("len(WeeklyCounts) = %d, want 52", len(got.WeeklyCounts))
	}
	if got.WeeklyCounts[0] != 2 || got.WeeklyCounts[51] != 53 {
		t.Errorf("unexpected truncated window: first=%d last=%d", got.WeeklyCounts[0], got.WeeklyCounts[51])
	}
	if got.ActiveWeeks != 52 || got.PeakWeekly != 53 {
		t.Errorf("ActiveWeeks/PeakWeekly = %d/%d, want 52/53", got.ActiveWeeks, got.PeakWeekly)
	}
	if len(got.Languages) != 5 {
		t.Fatalf("len(Languages) = %d, want 5 (top 4 + Other)", len(got.Languages))
	}
	if got.Languages[0].Name != "Go" || got.Languages[0].Color != "#00add8" {
		t.Errorf("unexpected top language: %+v", got.Languages[0])
	}
	if got.Languages[2].Name != "Python" || got.Languages[2].Color != defaultLangColor {
		t.Errorf("expected invalid color fallback for Python, got %+v", got.Languages[2])
	}
	if got.Languages[4].Name != "Other" || got.Languages[4].Bytes != 700 {
		t.Errorf("expected Other bucket with 700 bytes, got %+v", got.Languages[4])
	}
	for _, lang := range got.Languages {
		if lang.Name == "C#" || lang.Name == "MATLAB" {
			t.Errorf("excluded/archived language %q leaked into results", lang.Name)
		}
	}
}

func TestFetchTelemetryErrors(t *testing.T) {
	t.Run("missing username", func(t *testing.T) {
		c := NewClient("token")
		if _, err := c.FetchTelemetry(context.Background(), "   "); err == nil {
			t.Fatal("expected error for empty username")
		}
	})

	t.Run("missing token", func(t *testing.T) {
		c := NewClient("")
		if _, err := c.FetchTelemetry(context.Background(), "snyper103"); err == nil {
			t.Fatal("expected error for empty token")
		}
	})

	t.Run("http 502 error", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "upstream gateway timeout", http.StatusBadGateway)
		}))
		defer srv.Close()

		c := NewClient("token", WithEndpoint(srv.URL), WithHTTPClient(srv.Client()))
		_, err := c.FetchTelemetry(context.Background(), "snyper103")
		if err == nil || !strings.Contains(err.Error(), "status 502") {
			t.Fatalf("expected status 502 error, got %v", err)
		}
	})

	t.Run("graphql error payload", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"errors":[{"message":"API rate limit exceeded"}]}`))
		}))
		defer srv.Close()

		c := NewClient("token", WithEndpoint(srv.URL), WithHTTPClient(srv.Client()))
		_, err := c.FetchTelemetry(context.Background(), "snyper103")
		if err == nil || !strings.Contains(err.Error(), "API rate limit exceeded") {
			t.Fatalf("expected graphql error, got %v", err)
		}
	})
}
