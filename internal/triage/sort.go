package triage

import (
	"cmp"
	"slices"
	"strings"

	"github.com/josegonzalez/gmail-categorizer/internal/imap"
)

// SortMode represents the sort order for messages.
type SortMode int

const (
	SortDateDesc    SortMode = iota // newest first
	SortDateAsc                     // oldest first
	SortSubjectAsc                  // A→Z
	SortSubjectDesc                 // Z→A
)

// sortModeCount is the number of sort modes, used to cycle through them.
const sortModeCount = 4

// Next returns the sort mode that follows m, wrapping around.
func (m SortMode) Next() SortMode {
	return (m + 1) % sortModeCount
}

// Key returns the identifier used for the sort mode in URLs.
func (m SortMode) Key() string {
	switch m {
	case SortDateAsc:
		return "date-asc"
	case SortSubjectAsc:
		return "subject-asc"
	case SortSubjectDesc:
		return "subject-desc"
	default:
		return "date-desc"
	}
}

// ParseSortMode converts a key produced by SortMode.Key back into a SortMode.
// Unknown or empty keys return SortDateDesc.
func ParseSortMode(key string) SortMode {
	switch key {
	case "date-asc":
		return SortDateAsc
	case "subject-asc":
		return SortSubjectAsc
	case "subject-desc":
		return SortSubjectDesc
	default:
		return SortDateDesc
	}
}

// SortMessages sorts messages in place based on the given sort mode. Messages
// with the same subject are newest first, and messages with the same date go by
// UID, so the result does not depend on the order they started in.
func SortMessages(messages []*imap.Message, mode SortMode) {
	slices.SortFunc(messages, func(a, b *imap.Message) int {
		switch mode {
		case SortDateAsc:
			return compareDate(a, b)
		case SortSubjectAsc:
			return cmp.Or(compareSubject(a, b), compareDate(b, a))
		case SortSubjectDesc:
			return cmp.Or(compareSubject(b, a), compareDate(b, a))
		default: // SortDateDesc
			return compareDate(b, a)
		}
	})
}

// compareDate orders messages oldest first, then by UID.
func compareDate(a, b *imap.Message) int {
	return cmp.Or(a.Date.Compare(b.Date), cmp.Compare(a.UID, b.UID))
}

// compareSubject orders messages by subject, ignoring case.
func compareSubject(a, b *imap.Message) int {
	return cmp.Compare(strings.ToLower(a.Subject), strings.ToLower(b.Subject))
}
