package chat

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"github.com/maartenpeels/obsidian-rag-backend/internal/cli"
	"github.com/spf13/cobra"
	"github.com/tmc/langchaingo/llms"
	"github.com/tmc/langchaingo/llms/openai"
)

var (
	modelName    string
	apiBaseURL   string
	apiKey       string
	systemPrompt string
)

func init() {
	chatCmd := &cobra.Command{
		Use:   "chat",
		Short: "Start an interactive chat with the local LM Studio server",
		RunE: func(cmd *cobra.Command, args []string) error {
			ctx := cmd.Context()
			return runChat(ctx)
		},
	}

	chatCmd.Flags().StringVar(&modelName, "model", "lmstudio", "Model name served by LM Studio")
	chatCmd.Flags().StringVar(&apiBaseURL, "api-base-url", "http://localhost:1234/v1", "LM Studio OpenAI-compatible base URL")
	chatCmd.Flags().StringVar(&systemPrompt, "system-prompt", "You are a helpful assistant for Obsidian notes. Only answer with context in the notes, or if partially included. Reply with 'I don't know' if you don't have the information.", "System prompt to guide the assistant behavior")

	cli.RootCmd.AddCommand(chatCmd)
}

func runChat(ctx context.Context) error {
	opts := []openai.Option{
		openai.WithModel(modelName),
		openai.WithBaseURL(apiBaseURL),
	}
	if strings.TrimSpace(apiKey) != "" {
		opts = append(opts, openai.WithToken(apiKey))
	}

	llm, err := openai.New(opts...)
	if err != nil {
		return fmt.Errorf("failed to create LM Studio/OpenAI-compatible LLM client: %w", err)
	}

	fmt.Println("Starting chat with LM Studio (OpenAI-compatible) LLM.")
	fmt.Println("Type your message and press Enter. Type 'exit' or 'quit' to end.\n")

	scanner := bufio.NewScanner(os.Stdin)

	// Maintain a simple in-memory chat history.
	var history []llms.MessageContent

	// Optional system prompt at the beginning of the conversation.
	if systemPrompt != "" {
		history = append(history, llms.TextParts(llms.ChatMessageTypeSystem, systemPrompt))
	}

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			fmt.Println()
			break
		}

		userInput := strings.TrimSpace(scanner.Text())
		if userInput == "" {
			continue
		}
		if strings.EqualFold(userInput, "exit") || strings.EqualFold(userInput, "quit") {
			fmt.Println("Goodbye.")
			break
		}

		// Add the user's message to history.
		history = append(history, llms.TextParts(llms.ChatMessageTypeHuman, userInput))

		var assistantBuilder strings.Builder

		// Call the LLM with streaming enabled.
		_, err := llm.GenerateContent(ctx, history,
			llms.WithStreamingFunc(func(ctx context.Context, chunk []byte) error {
				text := string(chunk)
				assistantBuilder.WriteString(text)
				fmt.Print(text)
				return nil
			}),
		)
		if err != nil {
			return fmt.Errorf("LLM generation failed: %w", err)
		}

		fmt.Println()

		assistantReply := assistantBuilder.String()
		if assistantReply != "" {
			history = append(history, llms.TextParts(llms.ChatMessageTypeAI, assistantReply))
		}
	}

	return nil
}
