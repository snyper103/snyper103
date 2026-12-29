package svg

import (
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"

	"github.com/snyper103/snyper103/internal/github"
)

// Theme defines the visual theme for generated SVG panels.
type Theme string

const (
	ThemeDark  Theme = "dark"
	ThemeLight Theme = "light"
)

type palette struct {
	idSuffix        string
	bgStart         string
	bgEnd           string
	surface         string
	border          string
	gridLine        string
	textPrimary     string
	textSecondary   string
	accentStroke    string
	accentText      string
	secondaryStroke string
	secondaryText   string
	status          string
	pillBg          string
	pillBorder      string
	barTrack        string
}

var palettes = map[Theme]palette{
	ThemeDark: {
		idSuffix:        "Dark",
		bgStart:         "#0d1117",
		bgEnd:           "#111827",
		surface:         "#161b22",
		border:          "#30363d",
		gridLine:        "#21262d",
		textPrimary:     "#e6edf3",
		textSecondary:   "#8b949e",
		accentStroke:    "#38bdf8",
		accentText:      "#38bdf8",
		secondaryStroke: "#2dd4bf",
		secondaryText:   "#2dd4bf",
		status:          "#3fb950",
		pillBg:          "#132a1e",
		pillBorder:      "#238636",
		barTrack:        "#21262d",
	},
	ThemeLight: {
		idSuffix:        "Light",
		bgStart:         "#ffffff",
		bgEnd:           "#f8fafc",
		surface:         "#f6f8fa",
		border:          "#d0d7de",
		gridLine:        "#eaeef2",
		textPrimary:     "#1f2328",
		textSecondary:   "#57606a",
		accentStroke:    "#0284c7",
		accentText:      "#0369a1",
		secondaryStroke: "#0d9488",
		secondaryText:   "#0f766e",
		status:          "#1a7f37",
		pillBg:          "#dafbe1",
		pillBorder:      "#1a7f37",
		barTrack:        "#eaeef2",
	},
}

// RenderTelemetry builds a self-contained, GitHub-safe SVG telemetry card.
func RenderTelemetry(data github.TelemetryData, theme Theme) (string, error) {
	p, ok := palettes[theme]
	if !ok {
		return "", fmt.Errorf("unsupported theme %q", theme)
	}

	username := html.EscapeString(strings.TrimSpace(data.Username))
	if username == "" {
		username = "snyper103"
	}

	updatedLabel := "SYNCED"
	if !data.GeneratedAt.IsZero() {
		updatedLabel = "UPDATED " + data.GeneratedAt.UTC().Format("2006-01-02 15:04 UTC")
	}

	thirdLabel := "PUBLIC REPOS"
	thirdValue := fmt.Sprintf("%s active", formatInt(data.PublicRepos))
	if data.TotalStars >= 10 {
		thirdLabel = "PUBLIC REPOS / STARS"
		thirdValue = fmt.Sprintf("%s / %s", formatInt(data.PublicRepos), formatInt(data.TotalStars))
	}

	barsSVG := buildThroughputBars(data.WeeklyCounts, 300, 860, 90, 158, p)
	langBar, langLegend := buildLanguageSection(data.Languages, p)

	var b strings.Builder
	b.Grow(4096)

	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 900 235" width="900" height="235" role="img" aria-labelledby="telTitle%s telDesc%s">`, p.idSuffix, p.idSuffix)
	b.WriteByte('\n')
	fmt.Fprintf(&b, `  <title id="telTitle%s">Live GitHub Engineering Telemetry — @%s</title>`, p.idSuffix, username)
	b.WriteByte('\n')
	fmt.Fprintf(&b, `  <desc id="telDesc%s">Public telemetry for @%s: %s contributions in the last 12 months across %d active weeks and %d active public repositories.</desc>`,
		p.idSuffix, username, formatInt(data.TotalContributions), data.ActiveWeeks, data.PublicRepos)
	b.WriteByte('\n')

	fmt.Fprintf(&b, `  <defs>
    <linearGradient id="telBg%s" x1="0%%" y1="0%%" x2="100%%" y2="100%%">
      <stop offset="0%%" stop-color="%s" />
      <stop offset="100%%" stop-color="%s" />
    </linearGradient>
    <linearGradient id="barFill%s" x1="0%%" y1="0%%" x2="0%%" y2="100%%">
      <stop offset="0%%" stop-color="%s" />
      <stop offset="100%%" stop-color="%s" />
    </linearGradient>
    <clipPath id="langBarClip%s">
      <rect x="24" y="190" width="852" height="8" rx="4" />
    </clipPath>
    <style>
      .sans { font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", "Noto Sans", Helvetica, Arial, sans-serif; }
      .mono { font-family: ui-monospace, SFMono-Regular, "SF Mono", Menlo, Consolas, "Liberation Mono", monospace; }
      .live-dot { animation: livePulse 2.8s ease-in-out infinite; }
      @keyframes livePulse {
        0%%, 100%% { opacity: 1; }
        50%% { opacity: 0.35; }
      }
      @media (prefers-reduced-motion: reduce) {
        .live-dot { animation: none !important; }
      }
    </style>
  </defs>
`, p.idSuffix, p.bgStart, p.bgEnd, p.idSuffix, p.accentStroke, p.secondaryStroke, p.idSuffix)

	// Outer Container & Header
	fmt.Fprintf(&b, `  <rect x="1" y="1" width="898" height="233" rx="12" fill="url(#telBg%s)" stroke="%s" stroke-width="1.2" />
  <text x="24" y="30" class="mono" font-size="11" font-weight="600" fill="%s" letter-spacing="1.1">LIVE TELEMETRY // @%s</text>
  <rect x="576" y="14" width="86" height="22" rx="11" fill="%s" stroke="%s" stroke-width="1" />
  <circle cx="590" cy="25" r="3.5" fill="%s" class="live-dot" />
  <text x="600" y="29" class="mono" font-size="10" font-weight="600" fill="%s">SYNC: OK</text>
  <text x="876" y="29" class="mono" font-size="10" fill="%s" text-anchor="end">%s</text>
  <line x1="24" y1="46" x2="876" y2="46" stroke="%s" stroke-width="1" />
`, p.idSuffix, p.border, p.textPrimary, username, p.pillBg, p.pillBorder, p.status, p.status, p.textSecondary, html.EscapeString(updatedLabel), p.border)

	// Left Metric Tiles
	fmt.Fprintf(&b, `  <rect x="24" y="58" width="240" height="34" rx="7" fill="%s" stroke="%s" stroke-width="1" />
  <text x="36" y="79" class="mono" font-size="10" fill="%s">12M CONTRIBUTIONS</text>
  <text x="252" y="79" class="mono" font-size="12.5" font-weight="700" fill="%s" text-anchor="end">%s</text>

  <rect x="24" y="100" width="240" height="34" rx="7" fill="%s" stroke="%s" stroke-width="1" />
  <text x="36" y="121" class="mono" font-size="10" fill="%s">ACTIVE / PEAK WK</text>
  <text x="252" y="121" class="mono" font-size="12.5" font-weight="700" fill="%s" text-anchor="end">%d/52w · %d/wk</text>

  <rect x="24" y="142" width="240" height="34" rx="7" fill="%s" stroke="%s" stroke-width="1" />
  <text x="36" y="163" class="mono" font-size="10" fill="%s">%s</text>
  <text x="252" y="163" class="mono" font-size="12.5" font-weight="700" fill="%s" text-anchor="end">%s</text>
`,
		p.surface, p.border, p.textSecondary, p.textPrimary, formatInt(data.TotalContributions),
		p.surface, p.border, p.textSecondary, p.accentText, data.ActiveWeeks, data.PeakWeekly,
		p.surface, p.border, p.textSecondary, thirdLabel, p.secondaryText, thirdValue,
	)

	// Right 52-Week Throughput Bar Chart
	fmt.Fprintf(&b, `  <rect x="284" y="58" width="592" height="118" rx="8" fill="%s" stroke="%s" stroke-width="1" />
  <text x="300" y="76" class="mono" font-size="10" fill="%s" letter-spacing="0.8">52-WEEK CONTRIBUTION THROUGHPUT</text>
  <text x="860" y="76" class="mono" font-size="10" fill="%s" text-anchor="end">PEAK: %d/WK</text>
  <line x1="300" y1="90" x2="860" y2="90" stroke="%s" stroke-width="1" stroke-dasharray="3 4" />
  <line x1="300" y1="124" x2="860" y2="124" stroke="%s" stroke-width="1" stroke-dasharray="3 4" />
  <line x1="300" y1="158" x2="860" y2="158" stroke="%s" stroke-width="1" />
%s  <text x="300" y="170" class="mono" font-size="9" fill="%s">-52w</text>
  <text x="580" y="170" class="mono" font-size="9" fill="%s" text-anchor="middle">-26w</text>
  <text x="860" y="170" class="mono" font-size="9" fill="%s" text-anchor="end">NOW</text>
`,
		p.surface, p.border, p.textSecondary, p.accentText, data.PeakWeekly,
		p.gridLine, p.gridLine, p.gridLine,
		barsSVG,
		p.textSecondary, p.textSecondary, p.textSecondary,
	)

	// Footer Language Bar & Legend
	b.WriteString(langBar)
	b.WriteString(langLegend)
	b.WriteString("</svg>\n")

	return b.String(), nil
}

func buildThroughputBars(counts []int, minX, maxX, topY, bottomY float64, p palette) string {
	series := counts
	if len(series) == 0 {
		series = make([]int, 52)
	}

	maxVal := 0
	for _, c := range series {
		if c > maxVal {
			maxVal = c
		}
	}

	n := len(series)
	slot := (maxX - minX) / float64(n)
	barW := math.Min(slot*0.64, 12.0)
	if barW < 3.0 {
		barW = 3.0
	}
	availH := bottomY - topY

	var b strings.Builder
	for i, c := range series {
		x := minX + float64(i)*slot + (slot-barW)/2.0
		if maxVal <= 0 || c <= 0 {
			fmt.Fprintf(&b, `  <rect x="%.1f" y="%.1f" width="%.1f" height="2.5" rx="1.2" fill="%s" />`+"\n",
				x, bottomY-2.5, barW, p.barTrack)
			continue
		}
		ratio := float64(c) / float64(maxVal)
		if math.IsNaN(ratio) || math.IsInf(ratio, 0) {
			ratio = 0
		}
		h := math.Max(5.0, ratio*availH)
		y := bottomY - h
		fmt.Fprintf(&b, `  <rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="2" fill="url(#barFill%s)" />`+"\n",
			x, y, barW, h, p.idSuffix)
	}
	return b.String()
}

func buildLanguageSection(langs []github.LanguageStat, p palette) (string, string) {
	if len(langs) == 0 {
		bar := fmt.Sprintf(`  <rect x="24" y="190" width="852" height="8" rx="4" fill="%s" />`+"\n", p.barTrack)
		legend := fmt.Sprintf(`  <text x="24" y="216" class="mono" font-size="10.5" fill="%s">No active public repository language telemetry available yet.</text>`+"\n", p.textSecondary)
		return bar, legend
	}

	var bar strings.Builder
	fmt.Fprintf(&bar, `  <rect x="24" y="190" width="852" height="8" rx="4" fill="%s" />`+"\n", p.barTrack)
	fmt.Fprintf(&bar, `  <g clip-path="url(#langBarClip%s)">`+"\n", p.idSuffix)

	const totalWidth = 852.0
	cursorX := 24.0
	for i, lang := range langs {
		pct := lang.Percentage
		if math.IsNaN(pct) || math.IsInf(pct, 0) || pct < 0 {
			pct = 0
		}
		segWidth := (pct / 100.0) * totalWidth
		if i == len(langs)-1 {
			segWidth = (24.0 + totalWidth) - cursorX
			if segWidth < 0 {
				segWidth = 0
			}
		}
		color := safeColor(lang.Color, p.accentStroke)
		fmt.Fprintf(&bar, `    <rect x="%.2f" y="190" width="%.2f" height="8" fill="%s" />`+"\n", cursorX, segWidth, color)
		cursorX += segWidth
	}
	bar.WriteString("  </g>\n")

	var legend strings.Builder
	slotWidth := totalWidth / float64(len(langs))
	for i, lang := range langs {
		baseX := 24.0 + float64(i)*slotWidth
		color := safeColor(lang.Color, p.accentStroke)
		name := html.EscapeString(truncateLabel(lang.Name, 11))
		fmt.Fprintf(&legend, `  <circle cx="%.1f" cy="212" r="4" fill="%s" />`+"\n", baseX+4, color)
		fmt.Fprintf(&legend, `  <text x="%.1f" y="216" class="mono" font-size="10.5" fill="%s">%s <tspan fill="%s">%.1f%%</tspan></text>`+"\n",
			baseX+14, p.textPrimary, name, p.textSecondary, lang.Percentage)
	}

	return bar.String(), legend.String()
}

func truncateLabel(s string, maxRunes int) string {
	runes := []rune(strings.TrimSpace(s))
	if len(runes) <= maxRunes || maxRunes < 2 {
		return string(runes)
	}
	return string(runes[:maxRunes-1]) + "…"
}

func safeColor(raw, fallback string) string {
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
	return s
}

func formatInt(n int) string {
	sign := ""
	if n < 0 {
		sign = "-"
		n = -n
	}
	s := strconv.Itoa(n)
	if len(s) <= 3 {
		return sign + s
	}
	var out strings.Builder
	rem := len(s) % 3
	if rem > 0 {
		out.WriteString(s[:rem])
		out.WriteByte(',')
	}
	for i := rem; i < len(s); i += 3 {
		if i > rem {
			out.WriteByte(',')
		}
		out.WriteString(s[i : i+3])
	}
	return sign + out.String()
}
