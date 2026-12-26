package tui

import (
	"strings"

	"github.com/hebo4096/ak9s/internal/releases"
)

type releaseDetailView struct {
	release  releases.Release
	scroll   int
	maxLines int
	search   vimSearcher
}

func newReleaseDetailView(r releases.Release) releaseDetailView {
	return releaseDetailView{release: r, maxLines: 30}
}

func (d *releaseDetailView) up() {
	if d.scroll > 0 {
		d.scroll--
	}
}

func (d *releaseDetailView) down() {
	d.scroll++
}

func (d *releaseDetailView) clampScrollWithBudget(width int, lines []string, visualBudget int, search *vimSearcher) {
	maxLines := pickMaxLogicalLines(lines, d.scroll, width, visualBudget)
	maxScroll := len(lines) - maxLines
	if maxScroll < 0 {
		maxScroll = 0
	}
	if d.scroll > maxScroll {
		d.scroll = maxScroll
	}
	if d.scroll < 0 {
		d.scroll = 0
	}
}

func (d *releaseDetailView) renderScrollableWithMaxLines(width, maxLines int) string {
	lines := d.scrollableLines(width)
	firstLine := len(d.metaLines(width))
	return renderScrollable(lines, d.scroll, maxLines, width, &d.search, firstLine)
}

func (d *releaseDetailView) metaLines(_ int) []string {
	r := d.release
	var lines []string
	lines = append(lines, sectionStyle.Render("  Release"))
	lines = append(lines, renderField("  Tag", r.TagName))
	if r.Name != "" {
		lines = append(lines, renderField("  Title", r.Name))
	}
	lines = append(lines, renderField("  Published", r.PublishedAt.Format("2006-01-02 15:04 MST")))
	if r.HTMLURL != "" {
		lines = append(lines, renderField("  URL", r.HTMLURL))
	}
	lines = append(lines, "")
	return lines
}

// scrollableLines is the release-detail body that j/k scroll (notes + footer help).
func (d *releaseDetailView) scrollableLines(width int) []string {
	if width <= 0 {
		width = 120
	}
	r := d.release
	var lines []string
	lines = append(lines, sectionStyle.Render("  Release notes"))
	lines = append(lines, statusStyle.Render(strings.Repeat("─", min(width, 120))))
	for _, line := range strings.Split(r.Body, "\n") {
		lines = append(lines, statusStyle.Render("  "+line))
	}
	lines = append(lines, "")
	lines = append(lines, helpStyle.Render("esc/ctrl+c: clear search / back to list | / ?: search | n N: next/prev | r: refresh | ↑/↓: scroll | q: quit"))
	return lines
}

func (d *releaseDetailView) buildLines(width int) []string {
	meta := d.metaLines(width)
	scroll := d.scrollableLines(width)
	out := make([]string, 0, len(meta)+len(scroll))
	out = append(out, meta...)
	out = append(out, scroll...)
	return out
}

func (d *releaseDetailView) metaBlock(width int) string {
	return strings.Join(d.metaLines(width), "\n")
}

func (d *releaseDetailView) scrollToMatchInBody(viewportLines, width, visualBudget int) {
	v := &d.search
	if len(v.matches) == 0 || viewportLines < 1 {
		return
	}
	metaN := len(d.metaLines(width))
	line := v.matches[v.matchIdx].line
	relLine := line - metaN
	if relLine < 0 {
		d.scroll = 0
		return
	}
	target := relLine - viewportLines/4
	if target < 0 {
		target = 0
	}
	scrollLines := d.scrollableLines(width)
	maxL := pickMaxLogicalLines(scrollLines, target, width, visualBudget)
	maxScroll := len(scrollLines) - maxL
	if maxScroll < 0 {
		maxScroll = 0
	}
	if target > maxScroll {
		target = maxScroll
	}
	d.scroll = target
}
