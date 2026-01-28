package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"
)

// rootCmd is the base command for the backend CLI.
var rootCmd = &cobra.Command{
	Use:   "obsidian-rag-backend",
	Short: "Backend service for chatting with Obsidian notes",
	Long:  "A backend service for chatting with your Obsidian notes using a local LLM. (RAG coming later.)",
}

// Execute runs the root command.
func Execute(ctx context.Context) error {
	return rootCmd.ExecuteContext(ctx)
}

func main() {
	baseCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := Execute(baseCtx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
