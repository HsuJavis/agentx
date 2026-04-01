package command

import (
	"sort"
	"strings"

	"github.com/javis/agentx/internal/tool"
)

// RoutedMatch represents a routing match with a score.
type RoutedMatch struct {
	Kind  string // "tool" or "command"
	Name  string
	Score int
}

// Router performs token-based O(n) routing of prompts to tools and commands.
type Router struct {
	tools    *tool.ToolRegistry
	commands *CommandRegistry
}

// NewRouter creates a Router backed by the given registries.
func NewRouter(tools *tool.ToolRegistry, commands *CommandRegistry) *Router {
	return &Router{tools: tools, commands: commands}
}

// Route tokenizes a prompt and scores it against all tools and commands.
func (r *Router) Route(prompt string, limit int) []RoutedMatch {
	tokens := tokenize(prompt)
	if len(tokens) == 0 {
		return nil
	}

	var matches []RoutedMatch

	// Score commands
	for _, cmd := range r.commands.All() {
		score := scoreTokens(tokens, cmd.Name(), cmd.Description())
		if score > 0 {
			matches = append(matches, RoutedMatch{Kind: "command", Name: cmd.Name(), Score: score})
		}
	}

	// Score tools
	for _, t := range r.tools.All() {
		score := scoreTokens(tokens, t.Name(), t.Description())
		if score > 0 {
			matches = append(matches, RoutedMatch{Kind: "tool", Name: t.Name(), Score: score})
		}
	}

	sort.Slice(matches, func(i, j int) bool {
		if matches[i].Score != matches[j].Score {
			return matches[i].Score > matches[j].Score
		}
		return matches[i].Name < matches[j].Name
	})

	if limit > 0 && len(matches) > limit {
		matches = matches[:limit]
	}
	return matches
}

// tokenize splits prompt into lowercase tokens on spaces, slashes, and dashes.
func tokenize(prompt string) map[string]struct{} {
	replacer := strings.NewReplacer("/", " ", "-", " ", "_", " ")
	words := strings.Fields(replacer.Replace(strings.ToLower(prompt)))
	tokens := make(map[string]struct{}, len(words))
	for _, w := range words {
		if w != "" {
			tokens[w] = struct{}{}
		}
	}
	return tokens
}

// scoreTokens counts how many tokens match against the haystacks.
func scoreTokens(tokens map[string]struct{}, haystacks ...string) int {
	score := 0
	for token := range tokens {
		for _, h := range haystacks {
			if strings.Contains(strings.ToLower(h), token) {
				score++
				break
			}
		}
	}
	return score
}
