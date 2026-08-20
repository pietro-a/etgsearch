package sort

import (
	"strings"

	"github.com/pietro-a/etgsearch/pkg/etgerr"
)

type SortingType int

const (
	UnknownSorting SortingType = iota
	Date
	Views
	Forwards
)

const (
	DefaultSorting      = Date
	DefaultSortingOrder = Asc
)

func NewSortingType(s string) (SortingType, error) {
	switch strings.ToLower(s) {
	case "":
		return DefaultSorting, nil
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

type SortingOrderType int

const (
	UnknownSortingOrder SortingOrderType = iota
	Asc
	Desc
)

func NewSortingOrderType(s string) (SortingOrderType, error) {
	switch strings.ToLower(s) {
	case "":
		return DefaultSortingOrder, nil
	case "asc":
		return Asc, nil
	case "desc":
		return Desc, nil
	default:
		return UnknownSortingOrder, etgerr.ErrUnsupportedSortingOrderType
	}
}
