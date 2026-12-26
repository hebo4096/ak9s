package azure

import (
	"fmt"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
)

// MaintenanceConfig holds a planned-maintenance configuration summary for display.
type MaintenanceConfig struct {
	Name  string
	Lines []string
}

func mapMaintenanceConfigs(configs []*armcontainerservice.MaintenanceConfiguration) []MaintenanceConfig {
	var out []MaintenanceConfig
	for _, cfg := range configs {
		if cfg == nil {
			continue
		}
		name := deref(cfg.Name)
		if name == "" {
			name = "default"
		}
		lines := formatMaintenanceConfiguration(cfg)
		if len(lines) == 0 {
			lines = []string{"(no schedule configured)"}
		}
		out = append(out, MaintenanceConfig{Name: name, Lines: lines})
	}
	return out
}

func formatMaintenanceConfiguration(cfg *armcontainerservice.MaintenanceConfiguration) []string {
	if cfg == nil || cfg.Properties == nil {
		return nil
	}
	props := cfg.Properties
	var lines []string

	if mw := props.MaintenanceWindow; mw != nil {
		lines = append(lines, formatMaintenanceWindow(mw)...)
	}
	for _, tiw := range props.TimeInWeek {
		if line := formatTimeInWeek(tiw); line != "" {
			lines = append(lines, "Allowed: "+line)
		}
	}
	for _, span := range props.NotAllowedTime {
		if line := formatTimeSpan(span); line != "" {
			lines = append(lines, "Blocked: "+line)
		}
	}
	return lines
}

func formatMaintenanceWindow(mw *armcontainerservice.MaintenanceWindow) []string {
	var lines []string
	if mw.StartTime != nil && mw.DurationHours != nil {
		offset := deref(mw.UTCOffset)
		if offset == "" {
			offset = "+00:00"
		}
		lines = append(lines, fmt.Sprintf("Window: %s UTC%s for %dh", deref(mw.StartTime), offset, *mw.DurationHours))
	}
	if mw.StartDate != nil {
		lines = append(lines, "Starts: "+mw.StartDate.Format(time.DateOnly))
	}
	if mw.Schedule != nil {
		if s := formatSchedule(mw.Schedule); s != "" {
			lines = append(lines, "Recurrence: "+s)
		}
	}
	for _, d := range mw.NotAllowedDates {
		if d != nil && d.Start != nil && d.End != nil {
			lines = append(lines, fmt.Sprintf("Skip dates: %s → %s", d.Start.Format(time.DateOnly), d.End.Format(time.DateOnly)))
		}
	}
	return lines
}

func formatSchedule(s *armcontainerservice.Schedule) string {
	if s == nil {
		return ""
	}
	if d := s.Daily; d != nil && d.IntervalDays != nil {
		if *d.IntervalDays == 1 {
			return "daily"
		}
		return fmt.Sprintf("every %d days", *d.IntervalDays)
	}
	if w := s.Weekly; w != nil && w.IntervalWeeks != nil && w.DayOfWeek != nil {
		return fmt.Sprintf("every %d week(s) on %s", *w.IntervalWeeks, string(*w.DayOfWeek))
	}
	if m := s.AbsoluteMonthly; m != nil && m.DayOfMonth != nil && m.IntervalMonths != nil {
		return fmt.Sprintf("every %d month(s) on day %d", *m.IntervalMonths, *m.DayOfMonth)
	}
	if m := s.RelativeMonthly; m != nil && m.WeekIndex != nil && m.DayOfWeek != nil && m.IntervalMonths != nil {
		return fmt.Sprintf("every %d month(s) on %s %s", *m.IntervalMonths, string(*m.WeekIndex), string(*m.DayOfWeek))
	}
	return ""
}

func formatTimeInWeek(t *armcontainerservice.TimeInWeek) string {
	if t == nil || t.Day == nil {
		return ""
	}
	var hours []string
	for _, h := range t.HourSlots {
		if h != nil {
			hours = append(hours, fmt.Sprintf("%d", *h))
		}
	}
	if len(hours) == 0 {
		return string(*t.Day)
	}
	return fmt.Sprintf("%s hours %s", string(*t.Day), strings.Join(hours, ","))
}

func formatTimeSpan(t *armcontainerservice.TimeSpan) string {
	if t == nil || t.Start == nil || t.End == nil {
		return ""
	}
	return fmt.Sprintf("%s → %s", t.Start.Format(time.RFC3339), t.End.Format(time.RFC3339))
}
