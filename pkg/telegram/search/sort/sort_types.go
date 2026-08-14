package sort

import (
	"strings"

	"github.com/pietro-a/etgsearch/pkg/etgerr"
)

type SortingType int64

const (
	UnknownSorting SortingType = iota
	Date
	Views
	Forwards
)

func NewSortingType(s string) (SortingType, error) {
	switch strings.ToLower(s) {
	case "date":
		return Date, nil
	case "views":
		return Views, nil
	case "forwards":
		return Forwards, nil
	default:
		return UnknownSorting, etgerr.ErrUnsupportedSortingType
	}
}

type SortingOrderType int64

const (
	UnknownSortingOrder SortingOrderType = iota
	Asc
	Desc
)

func NewSortingOrderType(s string) (SortingOrderType, error) {
	switch strings.ToLower(s) {
	case "asc":
		return Asc, nil
	case "desc":
		return Desc, nil
	default:
		return UnknownSortingOrder, etgerr.ErrUnsupportedSortingOrderType
	}
}
