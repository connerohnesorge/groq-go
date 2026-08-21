// Package main demonstrates how to implement tools (function calling)
// with groq-go.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/conneroisu/groq-go"
	"github.com/conneroisu/groq-go/pkg/tools"
)

func main() {
	if err := run(context.Background()); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// weatherArgs is the JSON schema for the get_weather tool arguments.
type weatherArgs struct {
	Location string `json:"location"`
}

func run(ctx context.Context) error {
	key := os.Getenv("GROQ_KEY")
	if key == "" {
		return fmt.Errorf("GROQ_KEY is required")
	}
	client, err := groq.NewClient(key)
	if err != nil {
		return err
	}

	weatherTool := tools.Tool{
		Type: tools.ToolTypeFunction,
		Function: tools.FunctionDefinition{
			Name:        "get_weather",
			Description: "Get the current weather for a location.",
			Parameters: tools.FunctionParameters{
				Type: "object",
				Properties: map[string]tools.PropertyDefinition{
					"location": {
						Type:        "string",
						Description: "City and state, e.g. San Francisco, CA",
					},
				},
			},
		},
	}

	history := []groq.ChatCompletionMessage{
		{
			Role:    groq.RoleUser,
			Content: "What is the weather like in San Francisco?",
		},
	}

	for i := 0; i < 5; i++ {
		resp, err := client.ChatCompletion(ctx, groq.ChatCompletionRequest{
			Model:     groq.ModelLlama3Groq8B8192ToolUsePreview,
			Messages:  history,
			MaxTokens: 2000,
			Tools:     []tools.Tool{weatherTool},
		})
		if err != nil {
			return err
		}

		choice := resp.Choices[0]
		history = append(history, choice.Message)

		if choice.FinishReason != groq.ReasonFunctionCall {
			fmt.Println(choice.Message.Content)
			return nil
		}

		var args weatherArgs
		if err := json.Unmarshal(
			[]byte(choice.Message.FunctionCall.Arguments),
			&args,
		); err != nil {
			return err
		}

		name := choice.Message.FunctionCall.Name
		var result string
		switch name {
		case "get_weather":
			result = fmt.Sprintf("It is 72 degrees and sunny in %s.", args.Location)
		default:
			return fmt.Errorf("unknown tool %s", name)
		}

		history = append(history, groq.ChatCompletionMessage{
			Role:    groq.RoleFunction,
			Name:    name,
			Content: result,
		})
	}

	return fmt.Errorf("tool loop exceeded")
}
