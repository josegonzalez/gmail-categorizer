package stats

import (
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

// assertSorts checks that sort puts every shuffle of want into want's order.
func assertSorts[T any](t *testing.T, want []T, sort func([]T)) {
	t.Helper()
	for range 50 {
		got := slices.Clone(want)
		rand.Shuffle(len(got), func(i, j int) { got[i], got[j] = got[j], got[i] })
		sort(got)
		if !assert.Equal(t, want, got) {
			return
		}
	}
}

// assertSortsBothWays checks want in ascending order and its exact reverse in
// descending order.
func assertSortsBothWays[T any](t *testing.T, want []T, sort func([]T, bool)) {
	t.Helper()
	assertSorts(t, want, func(items []T) { sort(items, false) })
	reversed := slices.Clone(want)
	slices.Reverse(reversed)
	assertSorts(t, reversed, func(items []T) { sort(items, true) })
}

func TestSortByCount_TiesByAddress(t *testing.T) {
	assertSortsBothWays(t, []AddressStat{
		{Address: "z@example.com", Count: 1},
		{Address: "a@example.com", Count: 5},
		{Address: "b@example.com", Count: 5},
		{Address: "c@example.com", Count: 5},
		{Address: "a2@example.com", Count: 9},
	}, SortByCount)
}

func TestSortSpecialByCount_TiesBySenderThenRecipient(t *testing.T) {
	assertSortsBothWays(t, []SpecialAddressStat{
		{FromAddress: "z@x.example", ToAddress: "admin@example.com", Count: 1},
		{FromAddress: "a@x.example", ToAddress: "admin@example.com", Count: 5},
		{FromAddress: "a@x.example", ToAddress: "hi@example.com", Count: 5},
		{FromAddress: "b@x.example", ToAddress: "admin@example.com", Count: 5},
	}, SortSpecialByCount)
}

func TestSortSpecialByFrom_TiesByRecipient(t *testing.T) {
	assertSortsBothWays(t, []SpecialAddressStat{
		{FromAddress: "a@x.example", ToAddress: "admin@example.com", Count: 1},
		{FromAddress: "a@x.example", ToAddress: "email@example.com", Count: 9},
		{FromAddress: "a@x.example", ToAddress: "hi@example.com", Count: 5},
		{FromAddress: "b@x.example", ToAddress: "admin@example.com", Count: 5},
	}, SortSpecialByFrom)
}

func TestSort_EmptyAndSingle(t *testing.T) {
	SortByCount(nil, true)

	single := []AddressStat{{Address: "a@example.com", Count: 1}}
	SortByCount(single, true)
	assert.Equal(t, []AddressStat{{Address: "a@example.com", Count: 1}}, single)
}
