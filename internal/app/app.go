package app

import (
	"context"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/eduardolat/ccm/internal/config"
	"github.com/eduardolat/ccm/internal/domain"
	"github.com/eduardolat/ccm/internal/process"
	"github.com/eduardolat/ccm/internal/store"
	"github.com/eduardolat/ccm/internal/ui/components/activitybar"
	"github.com/eduardolat/ccm/internal/ui/components/header"
	"github.com/eduardolat/ccm/internal/ui/components/help"
	"github.com/eduardolat/ccm/internal/ui/components/logstream"
	"github.com/eduardolat/ccm/internal/ui/components/processlist"
)

// FocusedComponent indicates which component has focus
type FocusedComponent int

const (
	FocusProcessList FocusedComponent = iota
	FocusLogStream
	FocusSearch
)

// Model is the main application model
type Model struct {
	// Dependencies
	ctx     context.Context
	cancel  context.CancelFunc
	store   store.Store
	cfg     *config.Config
	scanner *process.Scanner

	// Layout state
	width       int
	height      int
	displayMode domain.DisplayMode

	// Component models
	header      header.Model
	processList processlist.Model
	logStream   logstream.Model
	activityBar activitybar.Model
	helpOverlay help.Model

	// UI state
	focused         FocusedComponent
	showHelp        bool
	showSearch      bool
	filterText      string
	activeSessionID string
	processes       []process.Process

	// Loading/error state
	loading bool
	err     error
}

// New creates a new application model
func New(ctx context.Context, st store.Store, cfg *config.Config) Model {
	ctx, cancel := context.WithCancel(ctx)

	return Model{
		ctx:         ctx,
		cancel:      cancel,
		store:       st,
		cfg:         cfg,
		scanner:     process.NewScanner(),
		displayMode: domain.DisplayModeDashboard,
		focused:     FocusProcessList,
		loading:     true,

		header:      header.New(),
		processList: processlist.New(),
		logStream:   logstream.New(),
		activityBar: activitybar.New(),
		helpOverlay: help.New(),
	}
}

// Init initializes the application
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.header.Init(),
		listenForStoreEvents(m.store),
		tickEverySecond(),
		scanProcesses(m.scanner),
	)
}
