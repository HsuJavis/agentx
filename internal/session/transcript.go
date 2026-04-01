package session

import "github.com/javis/agentx/pkg/types"

type TranscriptEntry struct {
	Message types.Message
	Usage   types.UsageSummary
}

type Transcript struct {
	entries []TranscriptEntry
}

func NewTranscript() *Transcript {
	return &Transcript{}
}

func (t *Transcript) Append(entry TranscriptEntry) {
	t.entries = append(t.entries, entry)
}

func (t *Transcript) Entries() []TranscriptEntry {
	return t.entries
}

func (t *Transcript) Len() int {
	return len(t.entries)
}

func (t *Transcript) Messages() []types.Message {
	msgs := make([]types.Message, len(t.entries))
	for i, e := range t.entries {
		msgs[i] = e.Message
	}
	return msgs
}

func (t *Transcript) TotalUsage() types.UsageSummary {
	var total types.UsageSummary
	for _, e := range t.entries {
		total = total.Add(e.Usage)
	}
	return total
}
