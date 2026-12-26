//go:build integration

package releases

import (
	"context"
	"os"
	"testing"
)

func TestFetchCalendarReleasesLive(t *testing.T) {
	if os.Getenv("AK9S_INTEGRATION") != "1" {
		t.Skip("set AK9S_INTEGRATION=1")
	}
	t.Parallel()
	items, err := FetchCalendarReleases(context.Background())
	if err != nil {
		t.Fatalf("FetchCalendarReleases: %v", err)
	}
	if len(items) == 0 {
		t.Fatal("expected releases")
	}
	if items[0].TagName == "" || items[0].Body == "" {
		t.Fatalf("unexpected first release: %+v", items[0])
	}
}
