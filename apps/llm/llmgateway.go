package llm

import (
	"context"
	"fmt"

	"ergo.services/ergo/act"
	"ergo.services/ergo/gen"
	openai "github.com/sashabaranov/go-openai"
)

type LlmGateway struct {
	act.Actor
}

func (g *LlmGateway) Init(_ ...any) error {
	g.Log().Info("[LlmGateway] started")
	return nil
}

func (g *LlmGateway) HandleMessage(_ gen.PID, message any) error {
	r, ok := message.(genReq)
	if !ok {
		return fmt.Errorf("[LlmGateway] unexpected message: %v", message)
	}
	return g.sendRequest(r)
}

func (g *LlmGateway) sendRequest(r genReq) error {
	config := openai.DefaultConfig(r.Config.APIKey)
	config.BaseURL = r.Config.Router
	client := openai.NewClientWithConfig(config)

	req := openai.ChatCompletionRequest{
		Model:       r.Config.Model,
		Temperature: r.Config.Temperature,
		TopP:        r.Config.TopP,
		MaxTokens:   r.Config.MaxTokens,
		Stream:      false,
		Messages: []openai.ChatCompletionMessage{
			{
				Role:    openai.ChatMessageRoleSystem,
				Content: r.Config.SystemPrompt,
			},
			{
				Role:    openai.ChatMessageRoleUser,
				Content: r.Config.Prompt,
			},
		},
	}

	resp, err := client.CreateChatCompletion(context.Background(), req)
	if err != nil {
		return fmt.Errorf("[LlmGateway] api error: %v", err)
	}
	if len(resp.Choices) == 0 {
		return fmt.Errorf("[LlmGateway] unexpected error: %v", resp)
	}

	result := genResult{
		Text:  resp.Choices[0].Message.Content,
		Usage: resp.Usage.TotalTokens,
	}

	r.Output = result

	return g.Send(producer, r)
}
