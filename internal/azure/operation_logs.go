package azure

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
)

// ClusterOperationLogEntry is one control-plane operation line for the TUI.
type ClusterOperationLogEntry struct {
	Time      time.Time
	EndTime   *time.Time
	Source    string // "AKS" or "Activity"
	Operation string
	Status    string
	Caller    string
	Message   string
}

const (
	// ActivityLogRetentionDays is Azure's default platform retention for the activity log.
	ActivityLogRetentionDays = 90
	// DefaultActivityLogQueryDays is how far back AK9S queries by default (within retention).
	DefaultActivityLogQueryDays = 30
)

// ListClusterOperationLogs merges recent AKS async operations and Activity Log events.
func (c *Client) ListClusterOperationLogs(ctx context.Context, subscriptionID, resourceGroup, clusterName, resourceID string, activityDays int) ([]ClusterOperationLogEntry, error) {
	if activityDays <= 0 {
		activityDays = DefaultActivityLogQueryDays
	}
	if activityDays > ActivityLogRetentionDays {
		activityDays = ActivityLogRetentionDays
	}
	if resourceID == "" && subscriptionID != "" && resourceGroup != "" && clusterName != "" {
		resourceID = fmt.Sprintf(
			"/subscriptions/%s/resourceGroups/%s/providers/Microsoft.ContainerService/managedClusters/%s",
			subscriptionID, resourceGroup, clusterName,
		)
	}

	aksOps, aksErr := c.listAKSResourceOperations(ctx, resourceID)
	actOps, actErr := c.listActivityLogForCluster(ctx, subscriptionID, resourceGroup, clusterName, resourceID, activityDays)
	if aksErr != nil && actErr != nil {
		return nil, fmt.Errorf("aks operations: %v; activity log: %w", aksErr, actErr)
	}

	merged := dedupeOperationEntries(append(aksOps, actOps...))
	sort.Slice(merged, func(i, j int) bool {
		return merged[i].Time.After(merged[j].Time)
	})
	return filterFailedOperationEntries(merged), nil
}

func isFailedOperationStatus(status string) bool {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "failed", "failure":
		return true
	default:
		return false
	}
}

func filterFailedOperationEntries(in []ClusterOperationLogEntry) []ClusterOperationLogEntry {
	out := make([]ClusterOperationLogEntry, 0, len(in))
	for _, e := range in {
		if isFailedOperationStatus(e.Status) {
			out = append(out, e)
		}
	}
	return out
}

func dedupeOperationEntries(in []ClusterOperationLogEntry) []ClusterOperationLogEntry {
	seen := make(map[string]struct{}, len(in))
	out := make([]ClusterOperationLogEntry, 0, len(in))
	for _, e := range in {
		key := e.Source + "|" + e.Time.UTC().Format(time.RFC3339Nano) + "|" + e.Operation + "|" + e.Status + "|" + e.Caller
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, e)
	}
	return out
}

func (c *Client) listAKSResourceOperations(ctx context.Context, resourceID string) ([]ClusterOperationLogEntry, error) {
	if resourceID == "" {
		return nil, fmt.Errorf("empty resource id")
	}
	token, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{"https://management.azure.com/.default"},
	})
	if err != nil {
		return nil, err
	}

	apiURL := fmt.Sprintf("https://management.azure.com%s/operations?api-version=2024-02-01", resourceID)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token.Token)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %s: %s", resp.Status, truncateForErr(body, 200))
	}

	var result struct {
		Value []struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			Status    string `json:"status"`
			StartTime string `json:"startTime"`
			EndTime   string `json:"endTime"`
			Error     struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		} `json:"value"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, err
	}

	var out []ClusterOperationLogEntry
	for _, op := range result.Value {
		opLabel := op.Name
		if opLabel == "" {
			opLabel = op.ID
		}
		entry := ClusterOperationLogEntry{
			Source:    "AKS",
			Operation: opLabel,
			Status:    op.Status,
		}
		if t := parseAzureTime(op.StartTime); !t.IsZero() {
			entry.Time = t
		}
		if t := parseAzureTime(op.EndTime); !t.IsZero() {
			entry.EndTime = &t
		}
		if entry.Time.IsZero() {
			entry.Time = time.Now().UTC()
		}
		if op.Error.Message != "" {
			msg := op.Error.Message
			if op.Error.Code != "" {
				msg = "[" + op.Error.Code + "] " + msg
			}
			entry.Message = msg
		}
		out = append(out, entry)
	}
	return out, nil
}

func (c *Client) listActivityLogForCluster(ctx context.Context, subscriptionID, resourceGroup, clusterName, resourceURI string, days int) ([]ClusterOperationLogEntry, error) {
	end := time.Now().UTC()
	start := end.AddDate(0, 0, -days)
	startS := start.Format("2006-01-02T15:04:05.0000000Z")
	endS := end.Format("2006-01-02T15:04:05.0000000Z")

	clusterSuffix := strings.ToLower("/managedclusters/" + clusterName)
	normalizedURI := strings.TrimSpace(resourceURI)
	// Activity log OData matching is brittle; try exact resourceId first, then RG-scoped fallback.
	filters := []string{
		fmt.Sprintf("eventTimestamp ge '%s' and eventTimestamp le '%s' and resourceId eq '%s'", startS, endS, normalizedURI),
		fmt.Sprintf("eventTimestamp ge '%s' and eventTimestamp le '%s' and resourceUri eq '%s'", startS, endS, normalizedURI),
	}
	if resourceGroup != "" {
		filters = append(filters, fmt.Sprintf(
			"eventTimestamp ge '%s' and eventTimestamp le '%s' and resourceGroupName eq '%s' and resourceProvider eq 'Microsoft.ContainerService'",
			startS, endS, resourceGroup,
		))
	}

	var lastErr error
	for _, filter := range filters {
		entries, err := c.listActivityLogPage(ctx, subscriptionID, filter, clusterSuffix)
		if err != nil {
			lastErr = err
			continue
		}
		if len(entries) > 0 {
			return entries, nil
		}
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, nil
}

func (c *Client) listActivityLogPage(ctx context.Context, subscriptionID, filter, clusterSuffix string) ([]ClusterOperationLogEntry, error) {
	token, err := c.cred.GetToken(ctx, policy.TokenRequestOptions{
		Scopes: []string{"https://management.azure.com/.default"},
	})
	if err != nil {
		return nil, err
	}

	next := fmt.Sprintf(
		"https://management.azure.com/subscriptions/%s/providers/Microsoft.Insights/eventtypes/management/values?api-version=2015-04-01&$filter=%s",
		subscriptionID,
		url.QueryEscape(filter),
	)

	var out []ClusterOperationLogEntry
	for next != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, next, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("Authorization", "Bearer "+token.Token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			return nil, err
		}
		body, err := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if err != nil {
			return nil, err
		}
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %s: %s", resp.Status, truncateForErr(body, 240))
		}

		var result struct {
			Value    []activityLogEvent `json:"value"`
			NextLink string             `json:"nextLink"`
		}
		if err := json.Unmarshal(body, &result); err != nil {
			return nil, err
		}
		for _, ev := range result.Value {
			if clusterSuffix != "" && !strings.Contains(strings.ToLower(ev.ResourceID), clusterSuffix) {
				continue
			}
			entry, ok := mapActivityLogEvent(ev)
			if ok {
				out = append(out, entry)
			}
		}
		next = result.NextLink
		if len(out) >= 200 {
			break
		}
	}
	return out, nil
}

type activityLogEvent struct {
	EventTimestamp string `json:"eventTimestamp"`
	ResourceID     string `json:"resourceId"`
	Caller         string `json:"caller"`
	Status         struct {
		Value string `json:"value"`
	} `json:"status"`
	OperationName struct {
		Value          string `json:"value"`
		LocalizedValue string `json:"localizedValue"`
	} `json:"operationName"`
	Properties struct {
		StatusMessage string `json:"statusMessage"`
		Message       string `json:"message"`
	} `json:"properties"`
}

func mapActivityLogEvent(ev activityLogEvent) (ClusterOperationLogEntry, bool) {
	opName := ev.OperationName.LocalizedValue
	if opName == "" {
		opName = ev.OperationName.Value
	}
	msg := ev.Properties.StatusMessage
	if msg == "" {
		msg = ev.Properties.Message
	}
	t := parseAzureTime(ev.EventTimestamp)
	if t.IsZero() {
		return ClusterOperationLogEntry{}, false
	}
	return ClusterOperationLogEntry{
		Time:      t,
		Source:    "Activity",
		Operation: opName,
		Status:    ev.Status.Value,
		Caller:    ev.Caller,
		Message:   strings.TrimSpace(msg),
	}, true
}

func parseAzureTime(s string) time.Time {
	if s == "" {
		return time.Time{}
	}
	for _, layout := range []string{
		time.RFC3339Nano,
		time.RFC3339,
		"2006-01-02T15:04:05.0000000Z",
		"2006-01-02T15:04:05",
	} {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC()
		}
	}
	return time.Time{}
}

func truncateForErr(b []byte, max int) string {
	s := string(b)
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}
