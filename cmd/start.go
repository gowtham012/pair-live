package cmd

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/gowtham012/pair-live/internal/context"
	"github.com/gowtham012/pair-live/internal/relay"
	"github.com/gowtham012/pair-live/internal/session"
	"github.com/gowtham012/pair-live/internal/tui"
	"github.com/gowtham012/pair-live/internal/watcher"
	"github.com/spf13/cobra"
)

var startCmd = &cobra.Command{
	Use:   "start [session-name]",
	Short: "Start a new pair programming session",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		name := "pair-session"
		if len(args) > 0 {
			name = args[0]
		}

		cwd, _ := os.Getwd()
		mgr := session.NewManager(cwd)
		state, err := mgr.CreateSession(name)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Pair session created: %s\n", name)
		fmt.Printf("Session code: PAIR-%s\n", state.SessionCode)
		fmt.Printf("Share this code with your partner.\n\n")

		// Set up relay
		relayClient := relay.NewClient(state.SessionCode)
		if err := relayClient.Connect(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: relay connection failed: %v\n", err)
		}

		// Set up context writer
		ctxWriter := context.NewWriter(mgr.DataDir(), name, state.SessionCode)

		// Set up file watcher
		fw := watcher.New(cwd, mgr.Username())
		if err := fw.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: file watcher failed: %v\n", err)
		}

		// Channels for TUI
		sendCh := make(chan string, 10)
		eventCh := make(chan relay.Event, 50)

		// Process outgoing messages
		go func() {
			for text := range sendCh {
				event := relay.NewChatEvent(mgr.Username(), text)
				relayClient.Send(event)
				ctxWriter.AddChat(event)
			}
		}()

		// Process file changes
		go func() {
			for change := range fw.Changes() {
				event := watcher.ToRelayEvent(change, mgr.Username())
				relayClient.Send(event)
				ctxWriter.AddActivity(event)
				mgr.IncrementMyEdits()

				// Also forward to TUI
				eventCh <- event
			}
		}()

		// Process incoming relay events
		go func() {
			for event := range relayClient.Incoming() {
				ctxWriter.AddActivity(event)
				mgr.RecordPartnerEvent(event.From, event.File)
				eventCh <- event
			}
		}()

		// Send join event
		relayClient.Send(relay.NewJoinEvent(mgr.Username()))

		// Start heartbeat
		go relayClient.StartHeartbeat(mgr.Username(), "", 5*1e9)

		// Launch TUI
		model := tui.NewModel(name, state.SessionCode, mgr.Username(), sendCh, eventCh)
		p := tea.NewProgram(model, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		// Cleanup
		fw.Stop()
		relayClient.Send(relay.NewLeaveEvent(mgr.Username()))
		relayClient.Close()
		ctxWriter.Clear()
		mgr.EndSession()

		fmt.Println("Session ended.")
	},
}

func init() {
	rootCmd.AddCommand(startCmd)
}
