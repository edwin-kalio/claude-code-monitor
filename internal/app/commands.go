package app

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eduardolat/ccm/internal/store"
	"github.com/eduardolat/ccm/internal/ui/components/header"
)

// listenForStoreEvents returns a command that listens for store events
func listenForStoreEvents(st store.Store) tea.Cmd {
	return func() tea.Msg {
		ch := st.Subscribe()
		event := <-ch
		return StoreEventMsg{Event: event}
	}
}

// tickEverySecond returns a command that ticks every second
func tickEverySecond() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return header.TickMsg(t)
	})
}
