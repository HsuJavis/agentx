package memory

import (
	"sort"
	"strings"
	"time"
)

// Search finds entries matching the query by keyword, optionally filtered by type,
// returning up to limit results sorted by creation time (newest first).
func (m *MemDir) Search(query string, memType *MemoryType, limit int) ([]MemoryEntry, error) {
	types := []MemoryType{MemorySession, MemoryTeam, MemoryKnowledge, MemoryInteraction}
	if memType != nil {
		types = []MemoryType{*memType}
	}

	var matches []MemoryEntry
	queryLower := strings.ToLower(query)
	for _, t := range types {
		entries, err := m.ListByType(t)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if strings.Contains(strings.ToLower(e.Content), queryLower) {
				matches = append(matches, e)
			}
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		return matches[i].CreatedAt.After(matches[j].CreatedAt)
	})

	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}
	return matches, nil
}

// Evict removes entries that have expired or exceed maxAge. Returns the count of evicted entries.
func (m *MemDir) Evict(maxAge time.Duration) (int, error) {
	types := []MemoryType{MemorySession, MemoryTeam, MemoryKnowledge, MemoryInteraction}
	cutoff := time.Now().Add(-maxAge)
	evicted := 0

	for _, t := range types {
		entries, err := m.ListByType(t)
		if err != nil {
			return evicted, err
		}
		for _, e := range entries {
			shouldEvict := false
			if e.ExpiresAt != nil && e.ExpiresAt.Before(time.Now()) {
				shouldEvict = true
			} else if e.CreatedAt.Before(cutoff) {
				shouldEvict = true
			}
			if shouldEvict {
				if err := m.Delete(e.ID); err != nil {
					return evicted, err
				}
				evicted++
			}
		}
	}
	return evicted, nil
}

// FindRelevant performs simple keyword-overlap scoring to find the most relevant
// entries for the given query. Returns up to limit results.
func (m *MemDir) FindRelevant(query string, limit int) ([]MemoryEntry, error) {
	types := []MemoryType{MemorySession, MemoryTeam, MemoryKnowledge, MemoryInteraction}
	queryWords := tokenize(query)
	if len(queryWords) == 0 {
		return nil, nil
	}

	type scored struct {
		entry MemoryEntry
		score float64
	}
	var results []scored

	for _, t := range types {
		entries, err := m.ListByType(t)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			contentWords := tokenize(e.Content)
			s := overlapScore(queryWords, contentWords)
			if s > 0 {
				results = append(results, scored{entry: e, score: s})
			}
		}
	}

	sort.Slice(results, func(i, j int) bool {
		if results[i].score != results[j].score {
			return results[i].score > results[j].score
		}
		return results[i].entry.CreatedAt.After(results[j].entry.CreatedAt)
	})

	if limit > 0 && len(results) > limit {
		results = results[:limit]
	}

	entries := make([]MemoryEntry, len(results))
	for i, r := range results {
		entries[i] = r.entry
	}
	return entries, nil
}

// tokenize splits text into lowercase words for keyword matching.
func tokenize(text string) []string {
	words := strings.Fields(strings.ToLower(text))
	unique := make(map[string]struct{}, len(words))
	var result []string
	for _, w := range words {
		if _, seen := unique[w]; !seen {
			unique[w] = struct{}{}
			result = append(result, w)
		}
	}
	return result
}

// overlapScore computes the fraction of query words found in the content words.
func overlapScore(queryWords, contentWords []string) float64 {
	contentSet := make(map[string]struct{}, len(contentWords))
	for _, w := range contentWords {
		contentSet[w] = struct{}{}
	}
	hits := 0
	for _, w := range queryWords {
		if _, ok := contentSet[w]; ok {
			hits++
		}
	}
	return float64(hits) / float64(len(queryWords))
}
