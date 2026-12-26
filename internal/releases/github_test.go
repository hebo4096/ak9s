package releases

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchCalendarReleasesFiltersCalendarTags(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"tag_name":"v1.2.3","name":"skip","body":"x","html_url":"https://example.com","published_at":"2026-01-01T00:00:00Z"},
			{"tag_name":"2026-09-25","name":"Calendar","body":"notes","html_url":"https://github.com/Azure/AKS/releases/tag/2026-09-25","published_at":"2026-09-25T12:00:00Z"}
		]`))
	}))
	t.Cleanup(srv.Close)

	items, err := fetchCalendarReleases(context.Background(), srv.Client(), srv.URL)
	if err != nil {
		t.Fatalf("fetchCalendarReleases: %v", err)
	}
	if len(items) != 1 || items[0].TagName != "2026-09-25" || !strings.Contains(items[0].Body, "notes") {
		t.Fatalf("unexpected: %+v", items)
	}
}
