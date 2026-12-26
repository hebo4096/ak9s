package releases

import (
	"context"
	"testing"
)

func TestFetchCalendarReleases(t *testing.T) {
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
