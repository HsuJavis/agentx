package session

import "github.com/javis/agentx/pkg/types"

type CompactOptions struct {
	MaxMessages   int
	MaxTokens     int
	PreserveCount int
}

func DefaultCompactOptions() CompactOptions {
	return CompactOptions{
		MaxMessages:   100,
		MaxTokens:     100000,
		PreserveCount: 4,
	}
}

func Compact(messages []types.Message, opts CompactOptions) []types.Message {
	if len(messages) <= opts.MaxMessages && len(messages) <= opts.PreserveCount {
		return messages
	}
	if opts.PreserveCount >= len(messages) {
		return messages
	}

	preserved := messages[:opts.PreserveCount]
	tail := messages[opts.PreserveCount:]

	if len(messages) > opts.MaxMessages {
		keep := opts.MaxMessages - opts.PreserveCount
		if keep < 0 {
			keep = 0
		}
		if keep < len(tail) {
			tail = tail[len(tail)-keep:]
		}
	}

	result := make([]types.Message, 0, len(preserved)+len(tail))
	result = append(result, preserved...)
	result = append(result, tail...)
	return result
}
