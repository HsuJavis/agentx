package orchestrator

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/javis/agentx/internal/api"
	"github.com/javis/agentx/internal/permission"
	"github.com/javis/agentx/internal/tool"
	"github.com/javis/agentx/pkg/types"
)

// RunTurnLoop executes the multi-turn conversation loop. Each iteration:
// 1. Checks budget constraints
// 2. Prepares filtered tools and messages
// 3. Calls the LLM via streaming API
// 4. Accumulates content blocks from the stream
// 5. Executes any requested tools
// 6. Loops back if tool_use, otherwise returns
func (o *Orchestrator) RunTurnLoop(ctx context.Context) (*types.TurnResult, error) {
	var turnCount int
	var allDenials []types.PermissionDenial

	for {
		turnCount++

		// Budget check
		if o.budget != nil {
			if err := o.budget.Check(o.usage.Summary(), turnCount); err != nil {
				o.emit(ctx, NewMessageStopEvent(types.StopReasonBudgetExceeded))
				return &types.TurnResult{
					StopReason: types.StopReasonBudgetExceeded,
					Usage:      o.usage.Summary(),
					Denials:    allDenials,
				}, nil
			}
		}

		// Prepare filtered tools and schemas
		allowed := permission.FilterTools(o.tools.All(), o.permissions)
		filteredRegistry := tool.NewRegistry(allowed)
		schemas := filteredRegistry.AsSchemas()

		// Build API messages from session
		apiMessages := toAPIMessages(o.session.Messages())

		req := &api.MessageRequest{
			Messages:  apiMessages,
			Tools:     schemas,
			MaxTokens: 16384,
			System:    o.systemPrompt,
			Stream:    true,
		}

		if o.model != "" {
			req.Model = o.model
		}

		// Call LLM streaming
		stream, err := o.apiClient.Stream(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("api stream: %w", err)
		}

		o.emit(ctx, NewMessageStartEvent())

		// Accumulate content blocks from stream
		type blockBuilder struct {
			Type     string
			Text     string
			ID       string
			Name     string
			InputBuf string // accumulates partial_json fragments
		}
		var blocks []blockBuilder
		var stopReason types.StopReason
		var inputTokens, outputTokens int

		for ev := range stream {
			if ev.Err != nil {
				return nil, fmt.Errorf("stream error: %w", ev.Err)
			}

			switch ev.Type {
			case "message_start":
				if ev.Message != nil && ev.Message.Usage.InputTokens > 0 {
					inputTokens = ev.Message.Usage.InputTokens
				}

			case "content_block_start":
				if ev.Delta != nil {
					b := blockBuilder{Type: ev.Delta.Type, ID: ev.Delta.ID, Name: ev.Delta.Name}
					blocks = append(blocks, b)
					if ev.Delta.Type == "tool_use" {
						o.emit(ctx, NewToolMatchEvent(ev.Delta.Name))
					}
				}

			case "content_block_delta":
				if ev.Delta != nil && len(blocks) > 0 {
					idx := len(blocks) - 1
					switch ev.Delta.Type {
					case "text_delta":
						blocks[idx].Text += ev.Delta.Text
						o.emit(ctx, NewMessageDeltaEvent(ev.Delta.Text))
					case "input_json_delta":
						blocks[idx].InputBuf += ev.Delta.PartialJSON
					}
				}

			case "message_delta":
				if ev.StopReason != "" {
					stopReason = types.StopReason(ev.StopReason)
				}
				if ev.Usage != nil {
					outputTokens = ev.Usage.OutputTokens
				}

			case "message_stop":
				// Stream complete
			}
		}

		// Update usage
		o.usage.Add(inputTokens, outputTokens, 0)
		o.session.AddUsage(types.UsageSummary{
			InputTokens:  inputTokens,
			OutputTokens: outputTokens,
		})

		// Convert accumulated blocks to ContentBlocks
		var contentBlocks []types.ContentBlock
		for _, b := range blocks {
			cb := types.ContentBlock{Type: b.Type, Text: b.Text, ID: b.ID, Name: b.Name}
			if b.InputBuf != "" {
				cb.Input = json.RawMessage(b.InputBuf)
			}
			contentBlocks = append(contentBlocks, cb)
		}

		// Append assistant message to session
		assistantMsg := types.AssistantMessage(contentBlocks...)
		o.session.Append(assistantMsg)

		// If stop reason is not tool_use, we are done
		if stopReason != types.StopReasonToolUse {
			sr := stopReason
			if sr == "" {
				sr = types.StopReasonEndTurn
			}
			o.emit(ctx, NewMessageStopEvent(sr))
			return &types.TurnResult{
				Message:    assistantMsg,
				StopReason: sr,
				Usage:      o.usage.Summary(),
				Denials:    allDenials,
			}, nil
		}

		// Execute tool calls
		var toolResults []types.ContentBlock
		for _, block := range contentBlocks {
			if block.Type != "tool_use" {
				continue
			}

			// Permission check
			if o.permissions.Blocks(block.Name) {
				denial := permission.NewDenial(block.Name, "tool blocked by permission policy")
				o.audit.Record(denial)
				allDenials = append(allDenials, denial)
				o.emit(ctx, NewPermissionDenialEvent(denial))
				toolResults = append(toolResults, types.NewToolResultBlock(
					block.ID, "permission denied: "+denial.Reason, true,
				))
				continue
			}

			result, err := o.dispatcher.Dispatch(ctx, block.Name, block.Input)
			if err != nil {
				toolResults = append(toolResults, types.NewToolResultBlock(
					block.ID, fmt.Sprintf("tool error: %v", err), true,
				))
				o.emit(ctx, NewToolResultEvent(block.Name, fmt.Sprintf("error: %v", err)))
				continue
			}

			toolResults = append(toolResults, types.NewToolResultBlock(
				block.ID, result.Content, result.IsError,
			))
			o.emit(ctx, NewToolResultEvent(block.Name, result.Content))
		}

		// Append tool results as user message and continue the loop
		o.session.Append(types.Message{
			Role:    types.RoleUser,
			Content: toolResults,
		})
	}
}

// toAPIMessages converts session messages to API message format.
func toAPIMessages(msgs []types.Message) []api.Message {
	out := make([]api.Message, len(msgs))
	for i, m := range msgs {
		blocks := make([]api.ContentBlock, len(m.Content))
		for j, cb := range m.Content {
			blocks[j] = api.ContentBlock{
				Type:      cb.Type,
				Text:      cb.Text,
				ID:        cb.ID,
				Name:      cb.Name,
				Input:     json.RawMessage(cb.Input),
				ToolUseID: cb.ToolUseID,
				Content:   cb.Content,
				IsError:   cb.IsError,
			}
		}
		out[i] = api.Message{
			Role:    string(m.Role),
			Content: blocks,
		}
	}
	return out
}
