package main

import (
	"fmt"
	"html"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// The overview page (docs/spec/evals.md, the overview page): a picture at
// the top of evals/README.md, a verdict by hand and one made from the
// reports, the tables of facts below.

// olderAfter: a setup whose last run is older is not compared with today's.
const olderAfter = 30 * 24 * time.Hour

// setupView is one setup as the overview shows it.
type setupView struct {
	Setup, Name, Sub      string
	Passed, Measured      int
	CorePassed, CoreTotal int
	Pct, Median           float64
	CoreMissed            []string
}

// viewOf sums up a setup's last report. Median is the median answer time
// of the steps that are turns (they have model time; a step that puts in a
// mail or a message has none).
func viewOf(r Report) setupView {
	v := setupView{Setup: r.Setup, Name: r.Setup}
	if len(r.Models) == 1 {
		if _, model, ok := strings.Cut(r.Models[0], ": "); ok {
			// The model without its provider's prefix (qwen/…, google/…).
			v.Name = model[strings.LastIndex(model, "/")+1:]
		}
	}
	v.Sub = fmt.Sprintf("Mira %s · %s", r.Mira, firstN(r.Date, 10))
	var times []float64
	for _, s := range r.Scenarios {
		if s.NotRun {
			continue
		}
		v.Measured++
		if s.Passed {
			v.Passed++
		}
		if s.Core {
			v.CoreTotal++
			if s.Passed {
				v.CorePassed++
			} else {
				v.CoreMissed = append(v.CoreMissed, s.Name)
			}
		}
		for _, st := range s.StepTimes {
			if st.ModelMs > 0 {
				times = append(times, st.Median)
			}
		}
	}
	if v.Measured > 0 {
		v.Pct = 100 * float64(v.Passed) / float64(v.Measured)
	}
	v.Median = median(times)
	return v
}

func median(xs []float64) float64 {
	if len(xs) == 0 {
		return 0
	}
	s := append([]float64(nil), xs...)
	sort.Float64s(s)
	if n := len(s); n%2 == 1 {
		return s[n/2]
	} else {
		return (s[n/2-1] + s[n/2]) / 2
	}
}

// wrapName breaks a model's name at its hyphens into lines of at most
// width characters (a part longer stays whole).
func wrapName(name string, width int) []string {
	var out []string
	cur := ""
	for i, part := range strings.Split(name, "-") {
		if i < len(strings.Split(name, "-"))-1 {
			part += "-"
		}
		if cur != "" && len(cur)+len(part) > width {
			out = append(out, cur)
			cur = ""
		}
		cur += part
	}
	return append(out, cur)
}

func firstN(s string, n int) string {
	if len(s) < n {
		return s
	}
	return s[:n]
}

// splitOlder parts the setups into current and older ones by their last
// run's date against now.
func splitOlder(latest map[string]Report, now time.Time) (current, older []string) {
	for _, name := range keys(latest) {
		d, err := time.ParseInLocation("2006-01-02 15:04", latest[name].Date, now.Location())
		if err != nil || now.Sub(d) > olderAfter {
			older = append(older, name)
			continue
		}
		current = append(current, name)
	}
	return
}

// topicCells counts per topic and setup the scenarios measured and passed.
func topicCells(latest map[string]Report, setups []string, topicOf map[string]string) (topics []string, cells map[[2]string][2]int) {
	cells = map[[2]string][2]int{}
	seen := map[string]bool{}
	for _, name := range setups {
		for _, s := range latest[name].Scenarios {
			t := topicOf[s.Name]
			if s.NotRun || t == "" {
				continue
			}
			c := cells[[2]string{t, name}]
			c[1]++
			if s.Passed {
				c[0]++
			}
			cells[[2]string{t, name}] = c
			seen[t] = true
		}
	}
	topics = keys(seen)
	return
}

// The picture's colours: one hue light to dark for the share passed, a
// blue for the bars; text in the text inks.
var (
	shades = []string{"#e8f1fc", "#cce3fd", "#9dc8f7", "#6aabf1", "#338ced", "#2370cd", "#1757ac", "#0e3d7e"}
)

const (
	inkPrimary   = "#191919"
	inkSecondary = "#666666"
	barBlue      = "#257de0"
	barTrack     = "#f2f2f2"
)

// overviewSVG is the picture: the bars of the scenarios passed, the bar
// chart of the answer times and the table of topics × setups.
func overviewSVG(views []setupView, topics []string, cells map[[2]string][2]int) string {
	const W, pad, label = 1100.0, 36.0, 230.0
	esc := html.EscapeString
	var b strings.Builder
	rowH := 46.0
	passTop := 96.0
	timeTop := passTop + float64(len(views))*rowH + 70
	timeRow := 30.0
	heatTop := timeTop + 56 + float64(len(views))*timeRow + 60
	cw := (W - 2*pad - label) / float64(max(len(views), 1))
	heads := make([][]string, len(views))
	lines := 1
	for j, v := range views {
		heads[j] = wrapName(v.Name, int(cw/7.2))
		lines = max(lines, len(heads[j]))
	}
	headH := float64(lines)*15 + 6 // the table's column heads, wrapped
	cellH := 30.0
	H := heatTop + 60 + headH + float64(len(topics))*cellH + 70
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.0f %.0f" width="%.0f" font-family="Inter,Segoe UI,Helvetica,Arial,sans-serif">`+"\n", W, H, W)
	fmt.Fprintf(&b, `<rect width="%.0f" height="%.0f" rx="16" fill="#ffffff" stroke="#e5e5e5"/>`+"\n", W, H)
	fmt.Fprintf(&b, `<text x="%.0f" y="44" font-size="23" font-weight="700" fill="%s">Wie gut läuft Mira mit welchem Modell?</text>`+"\n", pad, inkPrimary)
	fmt.Fprintf(&b, `<text x="%.0f" y="68" font-size="13" fill="%s">Bestandene Szenarien (Ergebnis und Verhalten, 3 Läufe je Szenario) und Kern-Szenarien, je Modell</text>`+"\n", pad, inkSecondary)

	// The scenarios passed.
	x0, bw := pad+label, W-2*pad-label-200
	for i, v := range views {
		y := passTop + float64(i)*rowH
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="15" font-weight="600" fill="%s">%s</text>`+"\n", pad, y+18, inkPrimary, esc(v.Name))
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="11" fill="%s">%s</text>`+"\n", pad, y+34, inkSecondary, esc(v.Sub))
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.0f" height="22" rx="4" fill="%s"/>`+"\n", x0, y+5, bw, barTrack)
		w := bw * v.Pct / 100
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.1f" height="22" rx="4" fill="%s"/>`+"\n", x0, y+5, w, barBlue)
		if w > 50 {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-size="12" font-weight="700" fill="#ffffff" text-anchor="end">%.0f %%</text>`+"\n", x0+w-8, y+21, v.Pct)
		} else {
			fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-size="12" font-weight="700" fill="%s">%.0f %%</text>`+"\n", x0+w+6, y+21, inkPrimary, v.Pct)
		}
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="12" fill="%s">%d/%d</text>`+"\n", x0+bw+12, y+21, inkPrimary, v.Passed, v.Measured)
		mark, col := "✓", "#006c10"
		if v.CorePassed < v.CoreTotal {
			mark, col = "✗", "#b42318"
		}
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="12" fill="%s">%s Kern %d/%d</text>`+"\n", x0+bw+80, y+21, col, mark, v.CorePassed, v.CoreTotal)
	}

	// The answer times.
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="16" font-weight="700" fill="%s">Antwortzeit</text>`+"\n", pad, timeTop, inkPrimary)
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="12" fill="%s">Median der Antworten je Modell, in Sekunden; ab 15 s sagt der Satellit eine Fehlermeldung</text>`+"\n", pad, timeTop+18, inkSecondary)
	tx, tw, tmax := pad+label, W-2*pad-label-60, 15.0
	scale := func(s float64) float64 { return tx + tw*math.Min(s, tmax)/tmax }
	zTop, zH := timeTop+36, float64(len(views))*timeRow+8
	for _, z := range []struct {
		from, to   float64
		fill, name string
	}{{0, 3, "#eaf6ec", "gut"}, {3, 8, "#fdf6e3", "brauchbar"}, {8, 15, "#fdeceb", "langsam"}} {
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.0f" width="%.1f" height="%.0f" fill="%s"/>`+"\n", scale(z.from), zTop, scale(z.to)-scale(z.from), zH, z.fill)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-size="11" fill="%s" text-anchor="middle">%s</text>`+"\n", (scale(z.from)+scale(z.to))/2, zTop+zH+16, inkSecondary, z.name)
	}
	for _, s := range []float64{0, 3, 8, 15} {
		fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-size="11" fill="%s" text-anchor="middle">%.0f s</text>`+"\n", scale(s), zTop-4, inkSecondary, s)
	}
	for i, v := range views {
		y := zTop + 6 + float64(i)*timeRow
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="13" fill="%s">%s</text>`+"\n", pad, y+14, inkPrimary, esc(v.Name))
		w := scale(v.Median) - tx
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="%.1f" height="18" rx="4" fill="%s"/>`+"\n", tx, y+1, math.Max(w, 2), barBlue)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-size="12" font-weight="600" fill="%s">%.1f s</text>`+"\n", tx+w+6, y+14, inkPrimary, v.Median)
	}

	// The topics × setups.
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="16" font-weight="700" fill="%s">Nach Themen</text>`+"\n", pad, heatTop, inkPrimary)
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="12" fill="%s">Anteil bestandener Szenarien je Thema: dunkler ist besser, die Zahl ist bestanden/gemessen, leer heißt nicht gemessen</text>`+"\n", pad, heatTop+18, inkSecondary)
	for j := range views {
		hx := pad + label + float64(j)*cw + cw/2
		for k, line := range heads[j] {
			hy := heatTop + 42 + headH - float64(len(heads[j])-k)*15
			fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-size="12" font-weight="600" fill="%s" text-anchor="middle">%s</text>`+"\n", hx, hy, inkPrimary, esc(line))
		}
	}
	for i, t := range topics {
		y := heatTop + 46 + headH + float64(i)*cellH
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="13" fill="%s">%s</text>`+"\n", pad, y+19, inkPrimary, esc(t))
		for j, v := range views {
			x := pad + label + float64(j)*cw
			c, ok := cells[[2]string{t, v.Setup}]
			if !ok || c[1] == 0 {
				fmt.Fprintf(&b, `<rect x="%.1f" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="#fafafa" stroke="#eeeeee"/>`+"\n", x+1, y+1, cw-2, cellH-2)
				continue
			}
			i := int(float64(c[0])/float64(c[1])*float64(len(shades)-1) + 0.5)
			ink := inkPrimary
			if i >= 4 {
				ink = "#ffffff"
			}
			fmt.Fprintf(&b, `<rect x="%.1f" y="%.0f" width="%.1f" height="%.0f" rx="4" fill="%s"/>`+"\n", x+1, y+1, cw-2, cellH-2, shades[i])
			fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" font-size="12" fill="%s" text-anchor="middle">%d/%d</text>`+"\n", x+cw/2, y+19, ink, c[0], c[1])
		}
	}
	ly := heatTop + 46 + headH + float64(len(topics))*cellH + 30
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="11" fill="%s">0 %%</text>`+"\n", pad, ly, inkSecondary)
	for i, s := range shades {
		fmt.Fprintf(&b, `<rect x="%.0f" y="%.0f" width="26" height="14" rx="3" fill="%s"/>`+"\n", pad+30+float64(i)*28, ly-11, s)
	}
	fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" font-size="11" fill="%s">100 %%</text>`+"\n", pad+30+float64(len(shades))*28+6, ly, inkSecondary)
	b.WriteString("</svg>\n")
	return b.String()
}

// figures is the verdict made from the reports: best, fastest, what no
// current setup passes, the core scenarios a setup misses.
func figures(views []setupView, latest map[string]Report, current []string) string {
	if len(views) == 0 {
		return ""
	}
	var b strings.Builder
	best := views[0]
	fmt.Fprintf(&b, "- **Bestes Ergebnis:** %s mit %d von %d Szenarien (%.0f %%), Kern-Szenarien %d von %d.\n",
		best.Name, best.Passed, best.Measured, best.Pct, best.CorePassed, best.CoreTotal)
	fast := views[0]
	for _, v := range views {
		if v.Median > 0 && (fast.Median == 0 || v.Median < fast.Median) {
			fast = v
		}
	}
	fmt.Fprintf(&b, "- **Schnellste Antworten:** %s, Median %.1f s.\n", fast.Name, fast.Median)
	measured, passedSomewhere := map[string]bool{}, map[string]bool{}
	for _, name := range current {
		for _, s := range latest[name].Scenarios {
			if s.NotRun {
				continue
			}
			measured[s.Name] = true
			if s.Passed {
				passedSomewhere[s.Name] = true
			}
		}
	}
	var nobody []string
	for _, n := range keys(measured) {
		if !passedSomewhere[n] {
			nobody = append(nobody, "`"+n+"`")
		}
	}
	if len(nobody) > 0 {
		fmt.Fprintf(&b, "- **Besteht kein Modell:** %s.\n", strings.Join(nobody, ", "))
	}
	for _, v := range views {
		if len(v.CoreMissed) > 0 {
			fmt.Fprintf(&b, "- **%s verfehlt Kern-Szenarien:** %s.\n", v.Name, "`"+strings.Join(v.CoreMissed, "`, `")+"`")
		}
	}
	return b.String()
}

// conclusion is the verdict by hand (evals/conclusion.md); empty without it.
func conclusion(dir string) (string, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "conclusion.md"))
	if os.IsNotExist(err) {
		return "", nil
	}
	return strings.TrimSpace(string(raw)), err
}
