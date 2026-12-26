package releases

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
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
	return fetchCalendarReleases(ctx, http.DefaultClient, releasesAPI)
}

func fetchCalendarReleases(ctx context.Context, client *http.Client, apiURL string) ([]Release, error) {
	if client == nil {
		client = http.DefaultClient
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "ak9s-tui")
	if token := strings.TrimSpace(os.Getenv("GITHUB_TOKEN")); token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("github releases: HTTP %d", resp.StatusCode)
	}

	return decodeCalendarReleases(resp.Body)
}

func decodeCalendarReleases(r io.Reader) ([]Release, error) {
	var raw []struct {
		TagName     string    `json:"tag_name"`
		Name        string    `json:"name"`
		Body        string    `json:"body"`
		HTMLURL     string    `json:"html_url"`
		PublishedAt time.Time `json:"published_at"`
	}
	if err := json.NewDecoder(r).Decode(&raw); err != nil {
		return nil, err
	}

	var out []Release
	for _, item := range raw {
		if !calendarTag.MatchString(item.TagName) {
			continue
		}
		out = append(out, Release{
			TagName:     item.TagName,
			Name:        strings.TrimSpace(item.Name),
			PublishedAt: item.PublishedAt,
			Body:        normalizeBody(item.Body),
			HTMLURL:     item.HTMLURL,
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
