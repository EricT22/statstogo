package main

import (
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const refreshInterval = 2 * time.Second

type tickMsg struct{}
type statsMsg Stats

type model struct {
	stats        Stats
	lastUpdate   time.Time
	width        int
	height       int
	loading      bool
	scrollOffset int
	totalLines   int // cached line count of the last full render
}

func newModel() model {
	return model{loading: true}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(
		fetchStatsCmd(),
		scheduleTick(),
	)
}

func scheduleTick() tea.Cmd {
	return tea.Tick(refreshInterval, func(time.Time) tea.Msg {
		return tickMsg{}
	})
}

func fetchStatsCmd() tea.Cmd {
	return func() tea.Msg {
		return statsMsg(collectStats())
	}
}

// maxScroll returns the highest valid scrollOffset given the current render height.
func (m model) maxScroll() int {
	max := m.totalLines - m.height
	if max < 0 {
		return 0
	}
	return max
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "Q", "ctrl+c":
			return m, tea.Quit
		case "r", "R":
			return m, fetchStatsCmd()
		case "up", "k":
			if m.scrollOffset > 0 {
				m.scrollOffset--
			}
		case "down", "j":
			if m.scrollOffset < m.maxScroll() {
				m.scrollOffset++
			}
		}

	case tea.MouseMsg:
		switch msg.Button {
		case tea.MouseButtonWheelUp:
			if m.scrollOffset > 0 {
				m.scrollOffset--
			}
		case tea.MouseButtonWheelDown:
			if m.scrollOffset < m.maxScroll() {
				m.scrollOffset++
			}
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.scrollOffset = 0
		if !m.loading {
			m.totalLines = countLines(renderDashboard(m))
		}
		return m, tea.ClearScreen

	case tickMsg:
		return m, tea.Batch(fetchStatsCmd(), scheduleTick())

	case statsMsg:
		m.stats = Stats(msg)
		m.lastUpdate = time.Now()
		m.loading = false
		m.totalLines = countLines(renderDashboard(m))
	}

	return m, nil
}

func (m model) View() string {
	if m.loading {
		return "\n\n  Collecting system stats...\n"
	}

	full := renderDashboard(m)

	if m.height == 0 {
		return full
	}
	lines := strings.Split(full, "\n")
	if len(lines) <= m.height {
		return full
	}

	offset := m.scrollOffset
	end := offset + m.height
	if end > len(lines) {
		end = len(lines)
	}
	return strings.Join(lines[offset:end], "\n")
}

func countLines(s string) int {
	return strings.Count(s, "\n") + 1
}
