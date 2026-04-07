package cmd

import (
	"fmt"
	"os"
	"time"

	"github.com/gowtham012/pair-live/internal/session"
	"github.com/spf13/cobra"
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show current pair session status",
	Run: func(cmd *cobra.Command, args []string) {
		cwd, _ := os.Getwd()
		mgr := session.NewManager(cwd)
		if err := mgr.Load(); err != nil {
			fmt.Fprintf(os.Stderr, "Error loading state: %v\n", err)
			os.Exit(1)
		}

		state := mgr.State()
		if state == nil {
			fmt.Println("No active session. Run `pair-live start <name>` to begin.")
			return
		}

		if state.Ended {
			fmt.Println("Last session ended. Run `pair-live start <name>` to begin a new one.")
			return
		}

		duration := time.Since(state.StartedAt)
		mins := int(duration.Minutes())

		fmt.Printf("Session: %s (PAIR-%s)\n", state.SessionName, state.SessionCode)
		fmt.Printf("Mode: %s | Duration: %dm\n", state.Mode, mins)
		fmt.Printf("You: %d edits | Partner: %d edits\n", state.MyEdits, state.PartnerEdits)

		if state.PartnerName != "" {
			fmt.Printf("Partner: %s (editing %s)\n", state.PartnerName, state.PartnerFile)
		} else {
			fmt.Println("Partner: waiting for someone to join...")
		}
	},
}

func init() {
	rootCmd.AddCommand(statusCmd)
}
