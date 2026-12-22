// Command chart draws the number of tools in README.md over time as an SVG.
//
// It reads every commit on the first-parent history of HEAD, so the chart
// shows the states that main had, not the steps inside a merged branch.
//
// Usage: go run scripts/chart.go <output.svg>
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// A tool is a list item that starts with an external link.
var toolRe = regexp.MustCompile(`(?m)^[ \t]*[-*][ \t]+\[[^\]]+\]\(https?://`)

type point struct {
	at    time.Time
	count int
}

func main() {
	log.SetFlags(0)
	if len(os.Args) != 2 {
		log.Fatal("usage: go run scripts/chart.go <output.svg>")
	}
	points := history()
	if len(points) == 0 {
		log.Fatal("no commit has a tool in README.md")
	}
	if err := os.WriteFile(os.Args[1], []byte(render(points)), 0o644); err != nil {
		log.Fatal(err)
	}
	last := points[len(points)-1]
	log.Printf("%s: %d commits, %d tools on %s", os.Args[1], len(points), last.count, last.at.Format(time.DateOnly))
}

func git(args ...string) string {
	out, err := exec.Command("git", args...).Output()
	if err != nil {
		log.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
	return string(out)
}

// history returns the tool count at each commit, oldest first. It skips the
// commits before the first tool.
func history() []point {
	if strings.TrimSpace(git("rev-parse", "--is-shallow-repository")) == "true" {
		log.Fatal("the clone is shallow: fetch the full history first")
	}
	var points []point
	for _, line := range strings.Split(strings.TrimSpace(git("log", "--first-parent", "--reverse", "--format=%H %ct")), "\n") {
		hash, stamp, _ := strings.Cut(line, " ")
		sec, err := strconv.ParseInt(stamp, 10, 64)
		if err != nil {
			log.Fatal(err)
		}
		n := len(toolRe.FindAllString(git("show", hash+":README.md"), -1))
		if n == 0 && len(points) == 0 {
			continue
		}
		points = append(points, point{time.Unix(sec, 0).UTC(), n})
	}
	return points
}

const (
	width, height            = 800.0, 320.0
	left, right, top, bottom = 48.0, 752.0, 76.0, 284.0
)

func render(points []point) string {
	first, last := points[0], points[len(points)-1]
	start, end := first.at, last.at
	if !end.After(start) {
		end = start.Add(24 * time.Hour)
	}
	peak := 1
	for _, p := range points {
		peak = max(peak, p.count)
	}

	// Both scales are linear. The x scale is linear in time, not in commits.
	x := func(t time.Time) float64 {
		return left + (right-left)*float64(t.Sub(start))/float64(end.Sub(start))
	}
	y := func(n int) float64 {
		return bottom - (bottom-top)*float64(n)/(float64(peak)*1.1)
	}

	var grid strings.Builder
	step := tickStep(peak)
	for n := 0; n <= peak; n += step {
		class := "grid"
		if n == 0 {
			class = "axis"
		}
		fmt.Fprintf(&grid, `  <line class="%s" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f"/>`+"\n", class, left, right, y(n), y(n))
		fmt.Fprintf(&grid, `  <text class="tick" x="%.1f" y="%.1f" text-anchor="end">%d</text>`+"\n", left-10, y(n)+4, n)
	}
	for _, t := range monthTicks(start, end) {
		fmt.Fprintf(&grid, `  <line class="axis" x1="%.1f" x2="%.1f" y1="%.1f" y2="%.1f"/>`+"\n", x(t), x(t), bottom, bottom+5)
		fmt.Fprintf(&grid, `  <text class="tick" x="%.1f" y="%.1f" text-anchor="middle">%s</text>`+"\n", x(t), bottom+21, t.Format("Jan 2006"))
	}

	// The count changes only at a commit, so the line is a step line.
	line := fmt.Sprintf("M%.1f %.1f", x(first.at), y(first.count))
	for _, p := range points[1:] {
		line += fmt.Sprintf("H%.1fV%.1f", x(p.at), y(p.count))
	}
	area := line + fmt.Sprintf("V%.1fH%.1fZ", bottom, left)

	summary := fmt.Sprintf("%d tools on %s, %s", last.count, last.at.Format(time.DateOnly), yearChange(points))
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" height="%.0f" role="img" aria-labelledby="title desc">
  <title id="title">Go bioinformatics tools in the list</title>
  <desc id="desc">%s</desc>
  <style>
    text { font-family: system-ui, -apple-system, "Segoe UI", sans-serif; fill: #666666; }
    .surface { fill: #ffffff; }
    .title { font-size: 16px; font-weight: 600; fill: #191919; }
    .sub { font-size: 13px; }
    .tick { font-size: 12px; font-variant-numeric: tabular-nums; }
    .value { font-size: 14px; font-weight: 600; fill: #191919; }
    .grid { stroke: #e7e7e7; }
    .axis { stroke: #c2c2c2; }
    .line { fill: none; stroke: #257de0; stroke-width: 2; stroke-linejoin: round; stroke-linecap: round; }
    .area { fill: #257de0; fill-opacity: 0.1; }
    .dot { fill: #257de0; stroke: #ffffff; stroke-width: 2; }
    @media (prefers-color-scheme: dark) {
      text { fill: #9c9c9c; }
      .surface { fill: #191919; }
      .title, .value { fill: #efefef; }
      .grid { stroke: #303030; }
      .axis { stroke: #474747; }
      .line { stroke: #338ced; }
      .area { fill: #338ced; }
      .dot { fill: #338ced; stroke: #191919; }
    }
  </style>
  <rect class="surface" width="%.0f" height="%.0f" rx="8"/>
  <text class="title" x="16" y="30">Go bioinformatics tools in the list</text>
  <text class="sub" x="16" y="50">%s</text>
%s  <path class="area" d="%s"/>
  <path class="line" d="%s"/>
  <circle class="dot" cx="%.1f" cy="%.1f" r="5"/>
  <text class="value" x="%.1f" y="%.1f">%d</text>
</svg>
`, width, height, width, height, summary, width, height, summary, grid.String(), area, line,
		x(last.at), y(last.count), x(last.at)+12, y(last.count)+5, last.count)
}

// yearChange compares the last count with the count one year before it, or
// with the first count if the list is younger than that.
func yearChange(points []point) string {
	last := points[len(points)-1]
	base, label := points[0], "since "+points[0].at.Format(time.DateOnly)
	yearAgo := last.at.AddDate(-1, 0, 0)
	for _, p := range points {
		if !p.at.After(yearAgo) {
			base, label = p, "in the last 12 months"
		}
	}
	if last.count == base.count {
		return "no change " + label
	}
	return strings.Replace(fmt.Sprintf("%+d %s", last.count-base.count, label), "-", "−", 1)
}

// tickStep returns the smallest 1-2-5 step that gives at most 5 intervals.
func tickStep(peak int) int {
	for scale := 1; ; scale *= 10 {
		for _, m := range []int{1, 2, 5} {
			if peak/(m*scale) <= 5 {
				return m * scale
			}
		}
	}
}

// monthTicks returns calendar ticks between start and end, at most 8.
func monthTicks(start, end time.Time) []time.Time {
	var ticks []time.Time
	for _, step := range []int{1, 3, 6, 12, 24, 60, 120} {
		ticks = ticks[:0]
		for t := time.Date(start.Year(), 1, 1, 0, 0, 0, 0, time.UTC); !t.After(end); t = t.AddDate(0, step, 0) {
			if !t.Before(start) {
				ticks = append(ticks, t)
			}
		}
		if len(ticks) <= 8 {
			break
		}
	}
	return ticks
}
