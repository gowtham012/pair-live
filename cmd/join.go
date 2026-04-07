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

var joinCmd = &cobra.Command{
	Use:   "join [session-code]",
	Short: "Join an existing pair programming session",
	Long:  "Join by session code (e.g. PAIR-7X3KAB) or leave empty for auto-discovery.",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		code := ""
		if len(args) > 0 {
			code = args[0]
		}

		cwd, _ := os.Getwd()
		mgr := session.NewManager(cwd)
		state, err := mgr.JoinSession(code)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		joinMethod := fmt.Sprintf("code PAIR-%s", state.SessionCode)
		if code == "" {
			joinMethod = "auto-discovery"
		}
		fmt.Printf("Connecting via %s...\n", joinMethod)
		fmt.Printf("Connected!\n\n")

		// Set up relay
		relayClient := relay.NewClient(state.SessionCode)
		if err := relayClient.Connect(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: relay connection failed: %v\n", err)
		}

		// Set up context writer
		ctxWriter := context.NewWriter(mgr.DataDir(), state.SessionName, state.SessionCode)

		// Set up file watcher
		fw := watcher.New(cwd, mgr.Username())
		if err := fw.Start(); err != nil {
			fmt.Fprintf(os.Stderr, "Warning: file watcher failed: %v\n", err)
		}

		// Channels
		sendCh := make(chan string, 10)
		eventCh := make(chan relay.Event, 50)

		go func() {
			for text := range sendCh {
				event := relay.NewChatEvent(mgr.Username(), text)
				relayClient.Send(event)
				ctxWriter.AddChat(event)
			}
		}()

		go func() {
			for change := range fw.Changes() {
				event := watcher.ToRelayEvent(change, mgr.Username())
				relayClient.Send(event)
				ctxWriter.AddActivity(event)
				mgr.IncrementMyEdits()
				eventCh <- event
			}
		}()

		go func() {
			for event := range relayClient.Incoming() {
				ctxWriter.AddActivity(event)
				mgr.RecordPartnerEvent(event.From, event.File)
				eventCh <- event
			}
		}()

		relayClient.Send(relay.NewJoinEvent(mgr.Username()))
		go relayClient.StartHeartbeat(mgr.Username(), "", 5*1e9)

		// Launch TUI
		model := tui.NewModel("joined-session", state.SessionCode, mgr.Username(), sendCh, eventCh)
		p := tea.NewProgram(model, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		fw.Stop()
		relayClient.Send(relay.NewLeaveEvent(mgr.Username()))
		relayClient.Close()
		ctxWriter.Clear()
		mgr.EndSession()

		fmt.Println("Session ended.")
	},
}

func init() {
	rootCmd.AddCommand(joinCmd)
}
