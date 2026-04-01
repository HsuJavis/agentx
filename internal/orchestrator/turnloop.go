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
// 1. Prepares messages and tool schemas
// 2. Checks budget constraints
// 3. Calls the LLM via streaming API
// 4. Processes the response and executes any requested tools
// 5. Loops back if the model requested tool use, otherwise returns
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

		// Call LLM
		stream, err := o.apiClient.Stream(ctx, req)
		if err != nil {
			return nil, fmt.Errorf("api stream: %w", err)
		}

		o.emit(ctx, NewMessageStartEvent())

		// Consume stream and accumulate content blocks
		var contentBlocks []types.ContentBlock
		var stopReason types.StopReason
		var turnUsage api.UsageSummary

		for ev := range stream {
			if ev.Err != nil {
				return nil, fmt.Errorf("stream error: %w", ev.Err)
			}

			switch ev.Type {
			case "content_block_delta":
				if ev.Delta != nil && ev.Delta.Type == "text_delta" {
					o.emit(ctx, NewMessageDeltaEvent(ev.Delta.Text))
				}

			case "content_block_start":
				if ev.Delta != nil && ev.Delta.Type == "tool_use" {
					o.emit(ctx, NewToolMatchEvent(ev.Delta.Name))
				}

			case "message_delta":
				if ev.StopReason != "" {
					stopReason = types.StopReason(ev.StopReason)
				}
				if ev.Usage != nil {
					turnUsage = *ev.Usage
				}

			case "message_stop":
				// Final event, response complete

			case "message_start":
				if ev.Message != nil {
					if ev.Message.Usage.InputTokens > 0 {
						turnUsage = ev.Message.Usage
					}
				}
			}
		}

		// Build content blocks from the full response via a non-streaming call
		// to capture the complete blocks. In practice the stream has accumulated
		// them; here we re-send synchronously for the complete message.
		resp, err := o.apiClient.Send(ctx, &api.MessageRequest{
			Messages:  apiMessages,
			Tools:     schemas,
			MaxTokens: 16384,
			System:    o.systemPrompt,
		})
		if err != nil {
			return nil, fmt.Errorf("api send: %w", err)
		}

		stopReason = types.StopReason(resp.StopReason)
		turnUsage = resp.Usage

		for _, cb := range resp.Content {
			contentBlocks = append(contentBlocks, types.ContentBlock{
				Type:  cb.Type,
				Text:  cb.Text,
				ID:    cb.ID,
				Name:  cb.Name,
				Input: cb.Input,
			})
		}

		// Update usage tracking
		o.usage.Add(turnUsage.InputTokens, turnUsage.OutputTokens, 0)
		o.session.AddUsage(types.UsageSummary{
			InputTokens:  turnUsage.InputTokens,
			OutputTokens: turnUsage.OutputTokens,
		})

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

			// Permission check at execution time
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

			o.emit(ctx, NewToolMatchEvent(block.Name))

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
