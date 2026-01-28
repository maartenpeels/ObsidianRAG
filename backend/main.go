package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/maartenpeels/obsidian-rag-backend/internal/chat"
	"github.com/maartenpeels/obsidian-rag-backend/internal/cli"
	_ "github.com/maartenpeels/obsidian-rag-backend/internal/server"
)

// Execute runs the root command.
func Execute(ctx context.Context) error {
	return cli.RootCmd.ExecuteContext(ctx)
}

func main() {
	baseCtx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	if err := Execute(baseCtx); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
