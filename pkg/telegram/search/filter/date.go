package filter

import (
	"time"

	"github.com/pietro-a/etgsearch/internal/msg"
)

type DateFilter struct {
	fromDate *time.Time
	toDate   *time.Time
}

func NewDateFilter(fromDate, toDate *time.Time) *DateFilter {
	res := &DateFilter{
		fromDate: fromDate,
		toDate:   toDate,
	}

	return res
}

func (f *DateFilter) Filter(m *msg.Message) *msg.Message {
	if f.fromDate != nil && m.Date.Before(*f.fromDate) {
		return nil
	}

	if f.toDate != nil && m.Date.After(*f.toDate) {
		return nil
	}

	return m
}
