package sort

import (
	"strings"

	"github.com/pietro-a/etgsearch/pkg/etgerr"
)

// SortingType specifies the field used to sort messages.
type SortingType int

const (
	// UnknownSorting represents an unspecified or unsupported sorting type.
	UnknownSorting SortingType = iota
	// Date sorts messages by date.
	Date
	// Views sorts messages by view count.
	Views
	// Forwards sorts messages by forward count.
	Forwards
)

const (
	defaultSorting      = Date
	defaultSortingOrder = Asc
)

// NewSortingType parses a sorting type from its string representation.
func NewSortingType(s string) (SortingType, error) {
	switch strings.ToLower(s) {
	case "":
		return defaultSorting, nil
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

// SortingOrderType specifies the direction used to sort messages.
type SortingOrderType int

const (
	// UnknownSortingOrder represents an unspecified or unsupported sorting order.
	UnknownSortingOrder SortingOrderType = iota
	// Asc sorts messages in ascending order.
	Asc
	// Desc sorts messages in descending order.
	Desc
)

// NewSortingOrderType parses a sorting order from its string representation.
func NewSortingOrderType(s string) (SortingOrderType, error) {
	switch strings.ToLower(s) {
	case "":
		return defaultSortingOrder, nil
	case "asc":
		return Asc, nil
	case "desc":
		return Desc, nil
	default:
		return UnknownSortingOrder, etgerr.ErrUnsupportedSortingOrderType
	}
}
