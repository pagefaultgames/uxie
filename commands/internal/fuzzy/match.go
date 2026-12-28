// SPDX-FileCopyrightText: 2026 Pagefault Games
// SPDX-FileContributor: Bertie690
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package fuzzy

import (
	"cmp"
	"slices"
	"strings"
)

// MatchOptions contains options for [Match].
// The zero value matches exact substrings with no result limit.

type MatchOptions struct {
	// MaxDist is the maximum substring edit distance for valid matches,
	// used to prune out distant choices.
	//
	// A value of 0 will only count substring matches.
	MaxDist int
	// MaxOptions is the maximum number of options that will be returned.
	// Negative numbers (or 0) will return all results.
	MaxOptions int
}

// Match filters and ranks items against query using keys extracted by keyBy,
// returning a new slice with the sorted results.
//
// Matching is case-sensitive and uses restricted Damerau-Levenshtein substring distance.
// Results are filtered by [MatchOptions.MaxDist],
// ordered by prefix match, edit distance, shorter key, then lexicographical order
// (preserving input order for identical keys),
// and capped to [MatchOptions.MaxOptions] when positive.
func Match[T any](query string, items []T, keyBy func(T) string, opts MatchOptions) []T {
	type entry struct {
		key      string
		dist     int
		idx      int
		isPrefix bool
	}

	sorted := make([]entry, 0, len(items))
	for i, item := range items {
		key := keyBy(item)
		isPrefix := strings.HasPrefix(key, query)
		dist := substringEditDistanceDP(query, key)
		if dist > opts.MaxDist {
			continue
		}

		sorted = append(sorted, entry{
			key:      key,
			dist:     dist,
			idx:      i,
			isPrefix: isPrefix,
		})
	}
	slices.SortStableFunc(
		sorted,
		func(a, b entry) int {
			return cmp.Or(
				boolCmp(b.isPrefix, a.isPrefix),
				cmp.Compare(a.dist, b.dist),
				cmp.Compare(len(a.key), len(b.key)),
				cmp.Compare(a.key, b.key),
			)
		},
	)

	maxOptions := len(sorted)
	if opts.MaxOptions > 0 {
		maxOptions = min(len(sorted), opts.MaxOptions)
	}
	winners := make([]T, maxOptions)
	for i := range maxOptions {
		winners[i] = items[sorted[i].idx]
	}
	return winners
}

// substringEditDistanceDP computes the [restricted Damerau-Levenshtein distance] between 2 strings,
// or the minimum number of insertions/deletions/substitutions/adjacent swaps for query to become a substring of target.
//
// It runs in O(len(query) * len(target)) time.
//
// [restricted Damerau-Levenshtein distance]: https://en.wikipedia.org/wiki/Damerau%E2%80%93Levenshtein_distance#Optimal_string_alignment_distance
func substringEditDistanceDP(query, target string) int {
	queryRunes, targetRunes := []rune(query), []rune(target)
	table := make([][]int, len(queryRunes)+1)
	for i := range table {
		table[i] = make([]int, len(targetRunes)+1)
	}

	for i, row := range table {
		for j := range row {
			if i == 0 {
				table[i][j] = 0
				continue
			}
			if j == 0 {
				table[i][j] = i
				continue
			}
			if queryRunes[i-1] == targetRunes[j-1] {
				table[i][j] = table[i-1][j-1]
				continue
			}

			table[i][j] = 1 + min(
				table[i-1][j-1], // substitution
				table[i-1][j],   // deletion
				table[i][j-1],   // insertion
			)
			if i >= 2 && j >= 2 &&
				queryRunes[i-1] == targetRunes[j-2] &&
				queryRunes[i-2] == targetRunes[j-1] {
				table[i][j] = min(
					table[i][j],
					table[i-2][j-2]+1, // swap
				)
			}
		}
	}

	return slices.Min(table[len(table)-1])
}

func boolCmp(a, b bool) int {
	switch {
	case a == b:
		return 0
	case a:
		return 1
	default:
		return -1
	}
}
