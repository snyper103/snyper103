package github

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

const (
	defaultGraphQLEndpoint = "https://api.github.com/graphql"
	maxWeeks               = 52
	maxNamedLanguages      = 4
	defaultLangColor       = "#38bdf8"
	otherLangColor         = "#8b949e"
)

const telemetryQuery = `
query($login: String!) {
  user(login: $login) {
    login
    contributionsCollection {
      contributionCalendar {
        totalContributions
        weeks {
          contributionDays {
            contributionCount
          }
        }
      }
    }
    repositories(
      first: 100
      ownerAffiliations: OWNER
      privacy: PUBLIC
      isFork: false
      orderBy: {field: PUSHED_AT, direction: DESC}
    ) {
      totalCount
      nodes {
        isArchived
        stargazerCount
        languages(first: 10, orderBy: {field: SIZE, direction: DESC}) {
          edges {
            size
            node {
              name
              color
            }
          }
        }
      }
    }
  }
}
`

// LanguageStat represents aggregated public code footprint for a language.
type LanguageStat struct {
	Name       string
	Color      string
	Bytes      int64
	Percentage float64
}

// TelemetryData holds sanitized, public GitHub engineering telemetry.
type TelemetryData struct {
	Username           string
	GeneratedAt        time.Time
	TotalContributions int
	PublicRepos        int
	TotalStars         int
	ActiveWeeks        int
	PeakWeekly         int
	WeeklyCounts       []int
	Languages          []LanguageStat
}

// Option customizes a Client instance.
type Option func(*Client)

// WithEndpoint overrides the GitHub GraphQL API endpoint (useful in tests).
func WithEndpoint(endpoint string) Option {
	return func(c *Client) {
		if strings.TrimSpace(endpoint) != "" {
			c.endpoint = endpoint
		}
	}
}

// WithHTTPClient overrides the underlying HTTP client.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(c *Client) {
		if httpClient != nil {
			c.httpClient = httpClient
		}
	}
}

// WithClock overrides the clock used to stamp GeneratedAt.
func WithClock(now func() time.Time) Option {
	return func(c *Client) {
		if now != nil {
			c.now = now
		}
	}
}

// WithIncludeArchived controls whether archived repositories are included in stats.
func WithIncludeArchived(include bool) Option {
	return func(c *Client) {
		c.excludeArchived = !include
	}
}

// WithExcludeLanguages omits specific language names (case-insensitive) from aggregation.
func WithExcludeLanguages(langs []string) Option {
	return func(c *Client) {
		for _, lang := range langs {
			if normalized := strings.ToLower(strings.TrimSpace(lang)); normalized != "" {
				c.excludedLangs[normalized] = struct{}{}
			}
		}
	}
}

// Client fetches public profile telemetry from the GitHub GraphQL API.
type Client struct {
	endpoint        string
	token           string
	httpClient      *http.Client
	now             func() time.Time
	excludeArchived bool
	excludedLangs   map[string]struct{}
}

// NewClient creates a new GitHub telemetry client.
func NewClient(token string, opts ...Option) *Client {
	c := &Client{
		endpoint: defaultGraphQLEndpoint,
		token:    strings.TrimSpace(token),
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		now:             func() time.Time { return time.Now().UTC() },
		excludeArchived: true,
		excludedLangs:   make(map[string]struct{}),
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

type graphQLRequest struct {
	Query     string         `json:"query"`
	Variables map[string]any `json:"variables"`
}

type graphQLResponse struct {
	Data struct {
		User *struct {
			Login                   string `json:"login"`
			ContributionsCollection struct {
				ContributionCalendar struct {
					TotalContributions int `json:"totalContributions"`
					Weeks              []struct {
						ContributionDays []struct {
							ContributionCount int `json:"contributionCount"`
						} `json:"contributionDays"`
					} `json:"weeks"`
				} `json:"contributionCalendar"`
			} `json:"contributionsCollection"`
			Repositories struct {
				TotalCount int `json:"totalCount"`
				Nodes      []struct {
					IsArchived     bool `json:"isArchived"`
					StargazerCount int  `json:"stargazerCount"`
					Languages      struct {
						Edges []struct {
							Size int64 `json:"size"`
							Node struct {
								Name  string `json:"name"`
								Color string `json:"color"`
							} `json:"node"`
						} `json:"edges"`
					} `json:"languages"`
				} `json:"nodes"`
			} `json:"repositories"`
		} `json:"user"`
	} `json:"data"`
	Errors []struct {
		Message string `json:"message"`
	} `json:"errors"`
}

// FetchTelemetry queries GitHub GraphQL for public contribution and language metrics.
func (c *Client) FetchTelemetry(ctx context.Context, username string) (TelemetryData, error) {
	login := strings.TrimSpace(username)
	if login == "" {
		return TelemetryData{}, errors.New("username must not be empty")
	}
	if c.token == "" {
		return TelemetryData{}, errors.New("GitHub token must not be empty")
	}

	payload, err := json.Marshal(graphQLRequest{
		Query: telemetryQuery,
		Variables: map[string]any{
			"login": login,
		},
	})
	if err != nil {
		return TelemetryData{}, fmt.Errorf("marshal graphql request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint, bytes.NewReader(payload))
	if err != nil {
		return TelemetryData{}, fmt.Errorf("build graphql request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "snyper103-profilegen/1.1")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return TelemetryData{}, fmt.Errorf("execute graphql request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodySnippet, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return TelemetryData{}, fmt.Errorf("github api returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(bodySnippet)))
	}

	var decoded graphQLResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&decoded); err != nil {
		return TelemetryData{}, fmt.Errorf("decode graphql response: %w", err)
	}

	if len(decoded.Errors) > 0 {
		msgs := make([]string, 0, len(decoded.Errors))
		for _, e := range decoded.Errors {
			msgs = append(msgs, e.Message)
		}
		return TelemetryData{}, fmt.Errorf("github graphql errors: %s", strings.Join(msgs, "; "))
	}

	if decoded.Data.User == nil {
		return TelemetryData{}, fmt.Errorf("github user %q not found", login)
	}

	user := decoded.Data.User
	cal := user.ContributionsCollection.ContributionCalendar

	weeklyCounts := make([]int, 0, len(cal.Weeks))
	for _, w := range cal.Weeks {
		sum := 0
		for _, d := range w.ContributionDays {
			sum += d.ContributionCount
		}
		weeklyCounts = append(weeklyCounts, sum)
	}
	if len(weeklyCounts) > maxWeeks {
		weeklyCounts = weeklyCounts[len(weeklyCounts)-maxWeeks:]
	}

	activeWeeks := 0
	peakWeekly := 0
	for _, count := range weeklyCounts {
		if count > 0 {
			activeWeeks++
		}
		if count > peakWeekly {
			peakWeekly = count
		}
	}

	activeRepos := 0
	totalStars := 0
	langTotals := make(map[string]LanguageStat)
	var totalBytes int64

	for _, repo := range user.Repositories.Nodes {
		if c.excludeArchived && repo.IsArchived {
			continue
		}
		activeRepos++
		totalStars += repo.StargazerCount
		for _, edge := range repo.Languages.Edges {
			name := strings.TrimSpace(edge.Node.Name)
			if name == "" || edge.Size <= 0 {
				continue
			}
			if _, excluded := c.excludedLangs[strings.ToLower(name)]; excluded {
				continue
			}
			entry := langTotals[name]
			entry.Name = name
			if entry.Color == "" {
				entry.Color = sanitizeHexColor(edge.Node.Color, defaultLangColor)
			}
			entry.Bytes += edge.Size
			langTotals[name] = entry
			totalBytes += edge.Size
		}
	}

	publicRepoCount := activeRepos
	if !c.excludeArchived && user.Repositories.TotalCount > publicRepoCount {
		publicRepoCount = user.Repositories.TotalCount
	}

	languages := aggregateLanguages(langTotals, totalBytes)

	resolvedLogin := user.Login
	if resolvedLogin == "" {
		resolvedLogin = login
	}

	return TelemetryData{
		Username:           resolvedLogin,
		GeneratedAt:        c.now().UTC(),
		TotalContributions: cal.TotalContributions,
		PublicRepos:        publicRepoCount,
		TotalStars:         totalStars,
		ActiveWeeks:        activeWeeks,
		PeakWeekly:         peakWeekly,
		WeeklyCounts:       weeklyCounts,
		Languages:          languages,
	}, nil
}

func aggregateLanguages(totals map[string]LanguageStat, totalBytes int64) []LanguageStat {
	if len(totals) == 0 || totalBytes <= 0 {
		return nil
	}

	all := make([]LanguageStat, 0, len(totals))
	for _, stat := range totals {
		all = append(all, stat)
	}

	sort.Slice(all, func(i, j int) bool {
		if all[i].Bytes != all[j].Bytes {
			return all[i].Bytes > all[j].Bytes
		}
		return all[i].Name < all[j].Name
	})

	if len(all) > maxNamedLanguages+1 {
		top := all[:maxNamedLanguages]
		var otherBytes int64
		for _, rem := range all[maxNamedLanguages:] {
			otherBytes += rem.Bytes
		}
		all = append(top, LanguageStat{
			Name:  "Other",
			Color: otherLangColor,
			Bytes: otherBytes,
		})
	}

	for i := range all {
		all[i].Percentage = (float64(all[i].Bytes) / float64(totalBytes)) * 100.0
	}
	return all
}

func sanitizeHexColor(raw, fallback string) string {
	s := strings.TrimSpace(raw)
	if len(s) != 7 || s[0] != '#' {
		return fallback
	}
	for i := 1; i < len(s); i++ {
		ch := s[i]
		isHex := (ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')
		if !isHex {
			return fallback
		}
	}
	return strings.ToLower(s)
}
