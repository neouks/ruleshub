package handler

import (
	"fmt"
	"strings"
	"time"
)

const (
	defaultQueryPage     int64 = 1
	defaultQueryPageSize int64 = 10
	maxQueryPageSize     int64 = 100
)

func normalizePagination(page, pageSize int64) (int64, int64, error) {
	if page == 0 {
		page = defaultQueryPage
	}
	if pageSize == 0 {
		pageSize = defaultQueryPageSize
	}
	if page < 1 {
		return 0, 0, fmt.Errorf("page must be greater than or equal to 1")
	}
	if pageSize < 1 {
		return 0, 0, fmt.Errorf("page_size must be greater than or equal to 1")
	}
	if pageSize > maxQueryPageSize {
		return 0, 0, fmt.Errorf("page_size must be less than or equal to %d", maxQueryPageSize)
	}
	return page, pageSize, nil
}

func normalizeSortField(raw string, aliases map[string]string) (string, error) {
	field := strings.TrimSpace(raw)
	if field == "" {
		return "", nil
	}
	if aliases == nil {
		return "", fmt.Errorf("unsupported sort_field: %s", field)
	}
	if mapped, ok := aliases[field]; ok {
		return mapped, nil
	}
	return "", fmt.Errorf("unsupported sort_field: %s", field)
}

func parseSortOrder(raw string) (int, error) {
	order := strings.ToLower(strings.TrimSpace(raw))
	switch order {
	case "", "descend", "desc", "-1":
		return -1, nil
	case "ascend", "asc", "1":
		return 1, nil
	default:
		return 0, fmt.Errorf("unsupported sort_order: %s", raw)
	}
}

func normalizeDateRange(startDate, endDate string) (string, string, error) {
	startDate = strings.TrimSpace(startDate)
	endDate = strings.TrimSpace(endDate)

	var start time.Time
	var end time.Time
	var err error

	if startDate != "" {
		start, err = time.Parse("2006-01-02", startDate)
		if err != nil {
			return "", "", fmt.Errorf("invalid start_date, expected YYYY-MM-DD")
		}
	}
	if endDate != "" {
		end, err = time.Parse("2006-01-02", endDate)
		if err != nil {
			return "", "", fmt.Errorf("invalid end_date, expected YYYY-MM-DD")
		}
	}
	if !start.IsZero() && !end.IsZero() && end.Before(start) {
		return "", "", fmt.Errorf("end_date must be greater than or equal to start_date")
	}
	return startDate, endDate, nil
}
