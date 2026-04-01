package session

import (
	"encoding/json"
	"time"

	"github.com/javis/agentx/pkg/types"
)

type Session struct {
	id        string
	createdAt time.Time
	updatedAt time.Time
	messages  []types.Message
	usage     types.UsageSummary
}

func New(id string) *Session {
	now := time.Now()
	return &Session{
		id:        id,
		createdAt: now,
		updatedAt: now,
	}
}

func (s *Session) ID() string               { return s.id }
func (s *Session) CreatedAt() time.Time      { return s.createdAt }
func (s *Session) UpdatedAt() time.Time      { return s.updatedAt }
func (s *Session) Messages() []types.Message { return s.messages }
func (s *Session) Usage() types.UsageSummary { return s.usage }
func (s *Session) MessageCount() int         { return len(s.messages) }

func (s *Session) Append(msg types.Message) {
	s.messages = append(s.messages, msg)
	s.updatedAt = time.Now()
}

func (s *Session) AddUsage(u types.UsageSummary) {
	s.usage = s.usage.Add(u)
}

type sessionJSON struct {
	ID        string             `json:"id"`
	CreatedAt time.Time          `json:"created_at"`
	UpdatedAt time.Time          `json:"updated_at"`
	Messages  []types.Message    `json:"messages"`
	Usage     types.UsageSummary `json:"usage"`
}

func (s *Session) MarshalJSON() ([]byte, error) {
	return json.Marshal(sessionJSON{
		ID:        s.id,
		CreatedAt: s.createdAt,
		UpdatedAt: s.updatedAt,
		Messages:  s.messages,
		Usage:     s.usage,
	})
}

func (s *Session) UnmarshalJSON(data []byte) error {
	var j sessionJSON
	if err := json.Unmarshal(data, &j); err != nil {
		return err
	}
	s.id = j.ID
	s.createdAt = j.CreatedAt
	s.updatedAt = j.UpdatedAt
	s.messages = j.Messages
	s.usage = j.Usage
	return nil
}
