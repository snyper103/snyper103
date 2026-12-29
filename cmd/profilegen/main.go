package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/snyper103/snyper103/internal/github"
	"github.com/snyper103/snyper103/internal/svg"
)

func main() {
	user := flag.String("user", "snyper103", "GitHub username to collect public telemetry for")
	outDir := flag.String("out", "assets", "Directory where generated SVG files will be written")
	timeout := flag.Duration("timeout", 20*time.Second, "Maximum execution timeout for GitHub API calls")
	includeArchived := flag.Bool("include-archived", false, "Include archived public repositories in metrics and language stats")
	excludeLangs := flag.String("exclude-langs", "", "Comma-separated list of language names to omit from the language bar")
	flag.Parse()

	if err := run(*user, *outDir, *timeout, *includeArchived, parseCSV(*excludeLangs)); err != nil {
		fmt.Fprintf(os.Stderr, "profilegen error: %v\n", err)
		os.Exit(1)
	}
}

func run(user, outDir string, timeout time.Duration, includeArchived bool, excludeLangs []string) error {
	username := strings.TrimSpace(user)
	if username == "" {
		return errors.New("username must not be empty")
	}

	token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN"))
	if token == "" {
		return errors.New("GITHUB_TOKEN environment variable is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	client := github.NewClient(
		token,
		github.WithIncludeArchived(includeArchived),
		github.WithExcludeLanguages(excludeLangs),
	)
	telemetry, err := client.FetchTelemetry(ctx, username)
	if err != nil {
		return fmt.Errorf("fetch telemetry: %w", err)
	}

	darkSVG, err := svg.RenderTelemetry(telemetry, svg.ThemeDark)
	if err != nil {
		return fmt.Errorf("render dark telemetry svg: %w", err)
	}

	lightSVG, err := svg.RenderTelemetry(telemetry, svg.ThemeLight)
	if err != nil {
		return fmt.Errorf("render light telemetry svg: %w", err)
	}

	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return fmt.Errorf("ensure output directory %q: %w", outDir, err)
	}

	if err := writeFileAtomic(filepath.Join(outDir, "telemetry-dark.svg"), []byte(darkSVG)); err != nil {
		return fmt.Errorf("write telemetry-dark.svg: %w", err)
	}
	if err := writeFileAtomic(filepath.Join(outDir, "telemetry-light.svg"), []byte(lightSVG)); err != nil {
		return fmt.Errorf("write telemetry-light.svg: %w", err)
	}

	fmt.Printf(
		"Generated telemetry SVGs for @%s (contributions=%d, active_weeks=%d, public_repos=%d, stars=%d)\n",
		telemetry.Username,
		telemetry.TotalContributions,
		telemetry.ActiveWeeks,
		telemetry.PublicRepos,
		telemetry.TotalStars,
	)
	return nil
}

func parseCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func writeFileAtomic(targetPath string, content []byte) error {
	dir := filepath.Dir(targetPath)
	tmpFile, err := os.CreateTemp(dir, ".telemetry-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	cleanup := func() {
		_ = os.Remove(tmpPath)
	}

	if _, err := tmpFile.Write(content); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return err
	}
	if err := tmpFile.Chmod(0o644); err != nil {
		_ = tmpFile.Close()
		cleanup()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmpPath, targetPath); err != nil {
		cleanup()
		return err
	}
	return nil
}
