package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "pair-live",
	Short: "Real-time multiplayer coding. Any editor. Any AI.",
	Long:  "pair-live connects two developers in real-time with built-in chat, file change notifications, and AI context sharing. Works alongside Cursor, Claude Code, Codex, or any editor.",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
