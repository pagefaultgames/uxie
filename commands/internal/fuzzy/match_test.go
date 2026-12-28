// SPDX-FileCopyrightText: 2026 Pagefault Games
// SPDX-FileContributor: Bertie690
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package fuzzy

import (
	"slices"
	"testing"
)

func TestSubstringEditDistanceDP(t *testing.T) {
	tests := []struct {
		name   string
		query  string
		target string
		want   int
	}{
		{
			name:   "empty query matches anything",
			query:  "",
			target: "pokedex",
			want:   0,
		},
		{
			name:   "empty target deletes entire query",
			query:  "bug",
			target: "",
			want:   3,
		},
		{
			name:   "both empty",
			query:  "",
			target: "",
			want:   0,
		},
		{
			name:   "exact match",
			query:  "bug",
			target: "bug",
			want:   0,
		},
		{
			name:   "exact substring",
			query:  "bug",
			target: "known bugs",
			want:   0,
		},
		{
			name:   "single substitution",
			query:  "buy",
			target: "known bugs",
			want:   1,
		},
		{
			name:   "single deletion from query",
			query:  "buugs",
			target: "known bugs",
			want:   1,
		},
		{
			name:   "single insertion into query",
			query:  "bgs",
			target: "known bugs",
			want:   1,
		},
		{
			name:   "adjacent transposition costs one",
			query:  "bgu",
			target: "known bugs",
			want:   1,
		},
		{
			name:   "mid-word transposition",
			query:  "pkoedex",
			target: "pokedex",
			want:   1,
		},
		{
			name:   "two edits",
			query:  "pkedx",
			target: "pokedex",
			want:   2,
		},
		{
			name:   "query longer than target",
			query:  "known bugs",
			target: "bug",
			want:   7,
		},
		{
			name:   "multibyte runes exact substring",
			query:  "poké",
			target: "my pokédex",
			want:   0,
		},
		{
			name:   "multibyte runes transposition",
			query:  "poék",
			target: "my pokédex",
			want:   1,
		},
		{
			name:   "substring makes ca vs abc cost one",
			query:  "ca",
			target: "abc",
			want:   1,
		},
		{
			name:   "restricted OSA disallows edit inside swap",
			query:  "xxxcayyy",
			target: "xxxabcyyy",
			want:   3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := substringEditDistanceDP(tt.query, tt.target)
			if got != tt.want {
				t.Errorf("substringEditDistanceDP(%q, %q) = %d, want %d",
					tt.query, tt.target, got, tt.want)
			}
		})
	}
}

func TestMatch(t *testing.T) {
	identity := func(s string) string { return s }

	tests := []struct {
		name  string
		query string
		items []string
		opts  MatchOptions
		want  []string
	}{
		{
			name:  "ranking and tie breaking",
			query: "bug",
			items: []string{
				"known bugs", // substring, dist 0, not prefix
				"buggy",      // prefix, dist 0, len 5
				"bug",        // prefix, dist 0, len 3
				"bugs",       // prefix, dist 0, len 4
				"buga",       // prefix, dist 0, len 4 (lex before "bugs")
				"bgu",        // non-prefix, dist 1 (swap)
				"pokedex",    // dist 3 (filtered out)
			},
			opts: MatchOptions{MaxDist: 1},
			want: []string{"bug", "buga", "bugs", "buggy", "known bugs", "bgu"},
		},
		{
			name:  "zero max dist keeps only exact substrings",
			query: "bug",
			items: []string{"known bugs", "bgu", "bugs", "bux"},
			opts:  MatchOptions{MaxDist: 0},
			want:  []string{"bugs", "known bugs"},
		},
		{
			name:  "max options truncates results",
			query: "",
			items: []string{"delta", "alpha", "charlie", "bravo"},
			opts:  MatchOptions{MaxOptions: 2},
			want:  []string{"alpha", "bravo"},
		},
		{
			name:  "max options larger than matches clamps to length",
			query: "",
			items: []string{"delta", "alpha", "charlie", "bravo"},
			opts:  MatchOptions{MaxOptions: 10},
			want:  []string{"alpha", "bravo", "delta", "charlie"},
		},
		{
			name:  "negative max options returns all matches",
			query: "",
			items: []string{"delta", "alpha", "charlie", "bravo"},
			opts:  MatchOptions{MaxOptions: -1},
			want:  []string{"alpha", "bravo", "delta", "charlie"},
		},
		{
			name:  "empty items",
			query: "bug",
			items: nil,
			opts:  MatchOptions{MaxDist: 2, MaxOptions: 5},
			want:  nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			original := slices.Clone(tt.items)
			got := Match(tt.query, tt.items, identity, tt.opts)
			if !slices.Equal(got, tt.want) {
				t.Errorf("Match(%q, %v, %+v) = %v, want %v",
					tt.query, tt.items, tt.opts, got, tt.want)
			}
			if !slices.Equal(tt.items, original) {
				t.Errorf("Match() mutated input: got %v, want %v", tt.items, original)
			}
		})
	}
}

func TestMatchCustomStruct(t *testing.T) {
	type topic struct {
		id  int
		key string
	}
	items := []topic{
		{id: 1, key: "known bugs"},
		{id: 2, key: "bugs"},
	}

	got := Match("bug", items, func(x topic) string { return x.key }, MatchOptions{MaxDist: 1})
	want := []topic{
		{id: 2, key: "bugs"},
		{id: 1, key: "known bugs"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("Match() = %v, want %v", got, want)
	}
}
