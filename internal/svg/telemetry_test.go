package svg

import (
	"encoding/xml"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/snyper103/snyper103/internal/github"
)

func TestRenderTelemetryValidXMLBothThemes(t *testing.T) {
	sample := github.TelemetryData{
		Username:           "snyper103",
		GeneratedAt:        time.Date(2026, 12, 28, 4, 17, 0, 0, time.UTC),
		TotalContributions: 1248,
		PublicRepos:        18,
		TotalStars:         42,
		ActiveWeeks:        47,
		PeakWeekly:         61,
		WeeklyCounts:       []int{0, 4, 12, 8, 25, 61, 19, 10},
		Languages: []github.LanguageStat{
			{Name: "Go", Color: "#00add8", Bytes: 50000, Percentage: 50.0},
			{Name: "Java", Color: "#b07219", Bytes: 30000, Percentage: 30.0},
			{Name: "Python", Color: "#3572a5", Bytes: 20000, Percentage: 20.0},
		},
	}

	for _, theme := range []Theme{ThemeDark, ThemeLight} {
		t.Run(string(theme), func(t *testing.T) {
			out, err := RenderTelemetry(sample, theme)
			if err != nil {
				t.Fatalf("RenderTelemetry(%s) error: %v", theme, err)
			}
			assertValidXML(t, out)

			if !strings.Contains(out, `viewBox="0 0 900 235"`) {
				t.Errorf("missing expected viewBox in %s svg", theme)
			}
			if !strings.Contains(out, "1,248") {
				t.Errorf("expected formatted contribution count 1,248 in %s svg", theme)
			}
			if !strings.Contains(out, "PUBLIC REPOS / STARS") {
				t.Errorf("expected stars label when TotalStars >= 10 in %s svg", theme)
			}
			if !strings.Contains(out, "UPDATED 2026-12-28 04:17 UTC") {
				t.Errorf("missing UTC timestamp in %s svg", theme)
			}
		})
	}
}

func TestRenderTelemetryHidesLowStarCountAndEscapesXML(t *testing.T) {
	edge := github.TelemetryData{
		Username:     `snyper&<script>"103`,
		PublicRepos:  6,
		TotalStars:   1,
		WeeklyCounts: nil,
		Languages: []github.LanguageStat{
			{Name: "Jupyter Notebook & <DSL>", Color: `"><script>`, Bytes: 100, Percentage: 100.0},
		},
	}

	out, err := RenderTelemetry(edge, ThemeDark)
	if err != nil {
		t.Fatalf("RenderTelemetry edge case error: %v", err)
	}
	assertValidXML(t, out)

	if strings.Contains(out, "<script>") {
		t.Fatal("unescaped <script> tag detected in SVG output")
	}
	if strings.Contains(out, "PUBLIC REPOS / STARS") {
		t.Fatal("should omit stars counter when TotalStars < 10")
	}
	if !strings.Contains(out, "6 active") {
		t.Fatal("expected clean active repo count label")
	}
	if strings.Contains(out, "NaN") || strings.Contains(out, "Inf") {
		t.Fatal("invalid floating point coordinate detected in SVG output")
	}
}

func TestRenderTelemetryRejectsInvalidTheme(t *testing.T) {
	if _, err := RenderTelemetry(github.TelemetryData{}, Theme("dracula")); err == nil {
		t.Fatal("expected error for unsupported theme")
	}
}

func assertValidXML(t *testing.T, doc string) {
	t.Helper()
	dec := xml.NewDecoder(strings.NewReader(doc))
	for {
		if _, err := dec.Token(); err != nil {
			if err == io.EOF {
				return
			}
			t.Fatalf("generated SVG is not valid XML: %v", err)
		}
	}
}
