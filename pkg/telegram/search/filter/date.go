package filter

import (
	"time"

	"github.com/pietro-a/etgsearch/internal/msg"
)

// DateFilter accepts messages within the specified optional date range.
type DateFilter struct {
	fromDate *time.Time
	toDate   *time.Time
}

// NewDateFilter creates a date filter with optional lower and upper date bounds.
func NewDateFilter(fromDate, toDate *time.Time) *DateFilter {
	res := &DateFilter{
		fromDate: fromDate,
		toDate:   toDate,
	}

	return res
}

// Filter returns the message if its date satisfies the filter, or nil otherwise.
func (f *DateFilter) Filter(m *msg.Message) *msg.Message {
	if f.fromDate != nil && m.Date.Before(*f.fromDate) {
		return nil
	}

	if f.toDate != nil && m.Date.After(*f.toDate) {
		return nil
	}

	return m
}
