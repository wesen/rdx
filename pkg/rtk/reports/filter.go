package reports

import (
	"sort"
	"strings"
	"time"
)

type ReportFilter struct {
	Type        string
	InstanceID  string
	Since       *time.Time
	Until       *time.Time
	Limit       int
	Offset      int
	NewestFirst bool
}

func FilterReports(reports []Report, filter ReportFilter) []Report {
	filtered := make([]Report, 0, len(reports))
	typeFilter := strings.TrimSpace(strings.ToUpper(filter.Type))
	instanceFilter := strings.TrimSpace(filter.InstanceID)

	for _, report := range reports {
		if typeFilter != "" && strings.ToUpper(report.Type) != typeFilter {
			continue
		}
		if instanceFilter != "" && report.InstanceID != instanceFilter {
			continue
		}
		if filter.Since != nil || filter.Until != nil {
			reportTime, err := ParseReportTime(report.Added)
			if err == nil {
				if filter.Since != nil && reportTime.Before(*filter.Since) {
					continue
				}
				if filter.Until != nil && reportTime.After(*filter.Until) {
					continue
				}
			}
		}
		filtered = append(filtered, report)
	}

	sort.Slice(filtered, func(i, j int) bool {
		ti, errI := ParseReportTime(filtered[i].Added)
		tj, errJ := ParseReportTime(filtered[j].Added)
		if errI != nil && errJ != nil {
			return filtered[i].ID < filtered[j].ID
		}
		if errI != nil {
			return false
		}
		if errJ != nil {
			return true
		}
		if filter.NewestFirst {
			return ti.After(tj)
		}
		return ti.Before(tj)
	})

	start := filter.Offset
	if start < 0 {
		start = 0
	}
	if start >= len(filtered) {
		return []Report{}
	}
	end := len(filtered)
	if filter.Limit > 0 && start+filter.Limit < end {
		end = start + filter.Limit
	}
	return append([]Report{}, filtered[start:end]...)
}
