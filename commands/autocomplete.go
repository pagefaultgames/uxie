// SPDX-FileCopyrightText: 2026 Pagefault Games
// SPDX-FileContributor: Bertie690
//
// SPDX-License-Identifier: AGPL-3.0-or-later

package commands

import (
	"log/slog"
	"strings"

	"github.com/amatsagu/tempest"
	"github.com/pagefaultgames/uxie/commands/internal/fuzzy"
	"github.com/pagefaultgames/uxie/db"
	"github.com/pagefaultgames/uxie/utils"
)

// autocompleteCandidate pairs the matchable key for an autocomplete entry
// with the Discord choice returned when it matches.
type autocompleteCandidate struct {
	matchKey string
	choice   tempest.CommandOptionChoice
}

// candidateFetcher loads a slice of autocomplete candidates from a backing source.
type candidateFetcher func() ([]autocompleteCandidate, error)

// autocompleteHandler returns an autocomplete handler for optionName
// that collects candidates from fetchers, ranks them against the focused input,
// and truncates the result to [MAX_AUTOCOMPLETE_CHOICES].
// It panics if no fetchers are provided.
func autocompleteHandler(
	optionName string,
	fetchers ...candidateFetcher,
) func(ctx tempest.CommandInteraction) []tempest.CommandOptionChoice {
	if len(fetchers) == 0 {
		panic("autocompleteHandler requires at least one candidateFetcher")
	}

	return func(ctx tempest.CommandInteraction) []tempest.CommandOptionChoice {
		focusedText, ok := focusedStringOption(ctx, optionName)
		if !ok {
			return nil
		}

		var candidates []autocompleteCandidate
		for _, fetch := range fetchers {
			batch, err := fetch()
			if err != nil {
				utils.ErrorAttrs("Error fetching autocomplete candidates",
					slog.String("username", ctx.BaseUser().Username),
					slog.Uint64("ID", uint64(ctx.ID)),
					slog.String("commandName", ctx.Data.Name),
					slog.String("optionName", optionName),
					slog.Any("error", err),
				)
				return nil
			}
			candidates = append(candidates, batch...)
		}

		return rankAutocompleteCandidates(focusedText, candidates)
	}
}

func focusedStringOption(ctx tempest.CommandInteraction, optionName string) (string, bool) {
	name, val := ctx.GetFocusedValue()
	if name != optionName {
		return "", false
	}

	text, ok := val.(string)
	if !ok {
		utils.ErrorAttrs("Incorrect type given for autocomplete option",
			slog.String("username", ctx.BaseUser().Username),
			slog.Uint64("ID", uint64(ctx.ID)),
			slog.String("commandName", ctx.Data.Name),
			slog.String("optionName", name),
			slog.Any("value", val),
		)
		return "", false
	}

	return text, true
}

// rankAutocompleteCandidates filters candidates matching query, orders them,
// and returns at most MAX_AUTOCOMPLETE_CHOICES choices.
func rankAutocompleteCandidates(
	query string,
	candidates []autocompleteCandidate,
) []tempest.CommandOptionChoice {
	for i := range candidates {
		candidates[i].matchKey = normalizeForAutocomplete(candidates[i].matchKey)
	}

	matched := fuzzy.Match(
		normalizeForAutocomplete(query),
		candidates,
		func(c autocompleteCandidate) string {
			return c.matchKey
		},
		fuzzy.MatchOptions{
			// 0 for <3, 1 for 3-5 chars, 2 for 6+ (matches Elasticsearch AUTO)
			MaxDist:    min(len([]rune(query))/3, 2),
			MaxOptions: MAX_AUTOCOMPLETE_CHOICES,
		},
	)

	choices := make([]tempest.CommandOptionChoice, len(matched))
	for i, candidate := range matched {
		choices[i] = candidate.choice
	}
	return choices
}

func normalizeForAutocomplete(s string) string {
	return utils.NormalizeUnicode(strings.ToLower(s))
}

func fetchTopicCandidates() ([]autocompleteCandidate, error) {
	// NB: Not caching this is OK for now since it only takes ~200 microsecs in total.
	topics, err := db.GetAllTopics()
	if err != nil {
		return nil, err
	}

	candidates := make([]autocompleteCandidate, len(topics))
	for i, topic := range topics {
		candidates[i] = autocompleteCandidate{
			matchKey: topic.Name,
			choice: tempest.CommandOptionChoice{
				Name:  topic.Name,
				Value: topic.Name,
			},
		}
	}
	return candidates, nil
}

func fetchAliasCandidates() ([]autocompleteCandidate, error) {
	aliases, err := db.GetAllAliases()
	if err != nil {
		return nil, err
	}

	candidates := make([]autocompleteCandidate, len(aliases))
	for i, alias := range aliases {
		candidates[i] = autocompleteCandidate{
			matchKey: alias.AliasName,
			choice: tempest.CommandOptionChoice{
				Name: formatAliasText(
					alias.AliasName,
					alias.TopicName,
					MAX_AUTOCOMPLETE_CHOICE_NAME_LENGTH,
				),
				Value: alias.AliasName,
			},
		}
	}
	return candidates, nil
}
