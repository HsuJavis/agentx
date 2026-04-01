package testutil

import (
	"context"

	"github.com/javis/agentx/internal/api"
)

type MockClient struct {
	StreamFunc func(ctx context.Context, req *api.MessageRequest) (<-chan api.StreamEvent, error)
	SendFunc   func(ctx context.Context, req *api.MessageRequest) (*api.MessageResponse, error)
}

func (m *MockClient) Stream(ctx context.Context, req *api.MessageRequest) (<-chan api.StreamEvent, error) {
	if m.StreamFunc != nil {
		return m.StreamFunc(ctx, req)
	}
	ch := make(chan api.StreamEvent)
	close(ch)
	return ch, nil
}

func (m *MockClient) Send(ctx context.Context, req *api.MessageRequest) (*api.MessageResponse, error) {
	if m.SendFunc != nil {
		return m.SendFunc(ctx, req)
	}
	return &api.MessageResponse{}, nil
}

func NewMockClientWithResponse(resp *api.MessageResponse) *MockClient {
	return &MockClient{
		SendFunc: func(_ context.Context, _ *api.MessageRequest) (*api.MessageResponse, error) {
			return resp, nil
		},
	}
}

func NewMockClientWithEvents(events ...api.StreamEvent) *MockClient {
	return &MockClient{
		StreamFunc: func(_ context.Context, _ *api.MessageRequest) (<-chan api.StreamEvent, error) {
			ch := make(chan api.StreamEvent, len(events))
			for _, e := range events {
				ch <- e
			}
			close(ch)
			return ch, nil
		},
	}
}
