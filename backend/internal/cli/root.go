package cli

import "github.com/spf13/cobra"

// RootCmd is the base command for the backend CLI.
var RootCmd = &cobra.Command{
	Use:   "obsidian-rag-backend",
	Short: "Backend service for chatting with Obsidian notes",
	Long:  "A backend service for chatting with your Obsidian notes using a local LLM. (RAG coming later.)",
}
