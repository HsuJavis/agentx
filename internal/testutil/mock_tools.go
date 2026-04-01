package testutil

import (
	"context"
	"encoding/json"
)

type MockTool struct {
	NameFunc        func() string
	DescriptionFunc func() string
	InputSchemaFunc func() json.RawMessage
	RunFunc         func(ctx context.Context, input json.RawMessage) (string, error)
}

func (m *MockTool) Name() string {
	return m.NameFunc()
}

func (m *MockTool) Description() string {
	return m.DescriptionFunc()
}

func (m *MockTool) InputSchema() json.RawMessage {
	return m.InputSchemaFunc()
}

func (m *MockTool) Run(ctx context.Context, input json.RawMessage) (string, error) {
	return m.RunFunc(ctx, input)
}

func NewMockTool(name, description string, runFn func(ctx context.Context, input json.RawMessage) (string, error)) *MockTool {
	return &MockTool{
		NameFunc:        func() string { return name },
		DescriptionFunc: func() string { return description },
		InputSchemaFunc: func() json.RawMessage { return json.RawMessage(`{}`) },
		RunFunc:         runFn,
	}
}
