// SPDX-FileCopyrightText: 2026 Pagefault Games
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package commands

import (
	"fmt"
	"testing"

	"github.com/amatsagu/tempest"
)

func TestRankAutocompleteCandidates(t *testing.T) {
	candidates := []autocompleteCandidate{
		{
			matchKey: "Pokédex",
			choice:   tempest.CommandOptionChoice{Name: "Pokédex", Value: "Pokédex"},
		},
		{
			matchKey: "poke",
			choice: tempest.CommandOptionChoice{
				Name:  "poke --> very-long-target-topic-name",
				Value: "poke",
			},
		},
		{
			matchKey: "poker",
			choice:   tempest.CommandOptionChoice{Name: "poker", Value: "poker"},
		},
		{
			matchKey: "bugs",
			choice:   tempest.CommandOptionChoice{Name: "bugs", Value: "bugs"},
		},
	}

	got := rankAutocompleteCandidates("POKE", candidates)
	wantValues := []string{"poke", "poker", "Pokédex"}

	if len(got) != len(wantValues) {
		t.Fatalf("got %d choices (%v), want %d (%v)", len(got), got, len(wantValues), wantValues)
	}
	for i, want := range wantValues {
		if got[i].Value != want {
			t.Errorf("choice[%d].Value = %v, want %q", i, got[i].Value, want)
		}
	}
}

func TestRankAutocompleteCandidatesTruncates(t *testing.T) {
	candidates := make([]autocompleteCandidate, MAX_AUTOCOMPLETE_CHOICES+10)
	for i := range candidates {
		name := fmt.Sprintf("topic-%02d", i)
		candidates[i] = autocompleteCandidate{
			matchKey: name,
			choice:   tempest.CommandOptionChoice{Name: name, Value: name},
		}
	}

	got := rankAutocompleteCandidates("topic-", candidates)
	if len(got) != MAX_AUTOCOMPLETE_CHOICES {
		t.Fatalf("got %d choices, want %d", len(got), MAX_AUTOCOMPLETE_CHOICES)
	}
}
