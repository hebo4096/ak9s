package releases

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const releasesAPI = "https://api.github.com/repos/Azure/AKS/releases?per_page=30"

var calendarTag = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// Release is an AKS calendar release from GitHub.
type Release struct {
	TagName     string
	Name        string
	PublishedAt time.Time
	Body        string
	HTMLURL     string
}

// FetchCalendarReleases returns AKS releases whose tag matches YYYY-MM-DD.
func FetchCalendarReleases(ctx context.Context) ([]Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, releasesAPI, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ak9s-tui")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github releases: HTTP %d", resp.StatusCode)
	}

	var raw []struct {
		TagName     string    `json:"tag_name"`
		Name        string    `json:"name"`
		Body        string    `json:"body"`
		HTMLURL     string    `json:"html_url"`
		PublishedAt time.Time `json:"published_at"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, err
	}

	var out []Release
	for _, r := range raw {
		if !calendarTag.MatchString(r.TagName) {
			continue
		}
		out = append(out, Release{
			TagName:     r.TagName,
			Name:        strings.TrimSpace(r.Name),
			PublishedAt: r.PublishedAt,
			Body:        normalizeBody(r.Body),
			HTMLURL:     r.HTMLURL,
		})
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no calendar releases found")
	}
	return out, nil
}

func normalizeBody(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	s = strings.ReplaceAll(s, "\r", "\n")
	return strings.TrimSpace(s)
}
