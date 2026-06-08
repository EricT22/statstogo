package main

import (
	"fmt"
	"math"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// ── Palette ──────────────────────────────────────────────────────────────────

var (
	clrPurple = lipgloss.Color("#7C3AED")
	clrCyan   = lipgloss.Color("#06B6D4")
	clrGreen  = lipgloss.Color("#10B981")
	clrYellow = lipgloss.Color("#F59E0B")
	clrRed    = lipgloss.Color("#EF4444")
	clrGray   = lipgloss.Color("#6B7280")
	clrWhite  = lipgloss.Color("#F9FAFB")
	clrBorder = lipgloss.Color("#374151")
)

// ── Base styles ───────────────────────────────────────────────────────────────

var (
	titleStyle   = lipgloss.NewStyle().Foreground(clrPurple).Bold(true)
	sectionStyle = lipgloss.NewStyle().Foreground(clrCyan).Bold(true)
	labelStyle   = lipgloss.NewStyle().Foreground(clrGray)
	valueStyle   = lipgloss.NewStyle().Foreground(clrWhite)
	dimStyle     = lipgloss.NewStyle().Foreground(clrGray)

	panelStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(clrBorder).
			Padding(0, 1)

	headerStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(clrPurple).
			Padding(0, 1)
)

// ── Layout ────────────────────────────────────────────────────────────────────

func renderDashboard(m model) string {
	w := m.width
	if w < 60 {
		w = 60
	}

	// Each panel = content + 2 padding + 2 border = panelW + 4 total.
	// Two panels + 1 separator char = dashW.
	// dashW drives ALL rows so every element shares the same right edge.
	panelW := (w - 9) / 2
	if panelW < 20 {
		panelW = 20
	}
	dashW := panelW*2 + 9

	header := renderHeader(m, dashW)
	row1 := lipgloss.JoinHorizontal(lipgloss.Top,
		renderCPU(m.stats.CPU, panelW),
		" ",
		renderMemory(m.stats.Memory, panelW),
	)
	row2 := lipgloss.JoinHorizontal(lipgloss.Top,
		renderDisk(m.stats.Disks, panelW),
		" ",
		renderNetwork(m.stats.Network, panelW),
	)
	goPanel := renderGoRuntime(m.stats.GoRT, m.stats.Load, dashW)
	footer := renderFooter(m, dashW)

	return lipgloss.JoinVertical(lipgloss.Left, header, row1, row2, goPanel, footer)
}

// ── Widgets ───────────────────────────────────────────────────────────────────

func renderHeader(m model, w int) string {
	left := titleStyle.Render("◆ statstogo") + dimStyle.Render("  System Statistics Dashboard")
	right := dimStyle.Render("updated " + m.lastUpdate.Format("15:04:05"))
	inner := w - 6 // border(2) + padding(2) + a bit of margin
	gap := inner - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	return headerStyle.Width(w - 4).Render(left + strings.Repeat(" ", gap) + right)
}

func renderCPU(s CPUStat, w int) string {
	barW := w - 20
	if barW < 6 {
		barW = 6
	}

	lines := []string{sectionStyle.Render("CPU")}
	lines = append(lines, barLine("Overall ", s.Overall, barW))

	for i, p := range s.PerCore {
		lines = append(lines, barLine(fmt.Sprintf("Core %-3d", i), p, barW))
	}

	return panelStyle.Width(w).Render(strings.Join(lines, "\n"))
}

func renderMemory(s MemStat, w int) string {
	barW := w - 20
	if barW < 6 {
		barW = 6
	}

	lines := []string{sectionStyle.Render("MEMORY")}
	lines = append(lines, barLine("RAM     ", s.UsedPercent, barW))
	lines = append(lines, fmt.Sprintf("  %s  %s / %s",
		strings.Repeat(" ", 8),
		valueStyle.Render(bytesHuman(s.Used)),
		valueStyle.Render(bytesHuman(s.Total)),
	))
	lines = append(lines, "")

	if s.SwapTotal > 0 {
		lines = append(lines, barLine("Swap    ", s.SwapPercent, barW))
		lines = append(lines, fmt.Sprintf("  %s  %s / %s",
			strings.Repeat(" ", 8),
			valueStyle.Render(bytesHuman(s.SwapUsed)),
			valueStyle.Render(bytesHuman(s.SwapTotal)),
		))
	} else {
		lines = append(lines, dimStyle.Render("  No swap configured"))
	}

	return panelStyle.Width(w).Render(strings.Join(lines, "\n"))
}

func renderDisk(disks []DiskStat, w int) string {
	lines := []string{sectionStyle.Render("DISK")}
	if len(disks) == 0 {
		lines = append(lines, dimStyle.Render("  No disks found"))
		return panelStyle.Width(w).Render(strings.Join(lines, "\n"))
	}

	// Row 2 visual layout: 2 indent + 12 label + 1 sp + barW + 1 sp + 6 pct = barW + 22
	barW := w - 24
	if barW < 6 {
		barW = 6
	}

	// barIndent is the visual column where the bar starts:
	// 2 (indent) + 12 (label) + 1 (space) = 15
	const barIndent = 15
	barPrefix := strings.Repeat(" ", barIndent)

	for i, d := range disks {
		label := diskLabel(d.Path)
		// Row 1: full path flush with the bar's left edge
		lines = append(lines, barPrefix+dimStyle.Render(truncLeft(d.Path, w-barIndent-2)))
		// Row 2: shortname  bar  pct
		lines = append(lines, fmt.Sprintf("  %s %s %s",
			labelStyle.Render(fmt.Sprintf("%-12s", label)),
			progressBar(d.UsedPercent, barW),
			valueStyle.Render(fmt.Sprintf("%5.1f%%", d.UsedPercent)),
		))
		// Row 3: used / total, flush with the bar's left edge
		lines = append(lines, barPrefix+valueStyle.Render(bytesHuman(d.Used)+" / "+bytesHuman(d.Total)))
		if i < len(disks)-1 {
			lines = append(lines, "")
		}
	}

	return panelStyle.Width(w).Render(strings.Join(lines, "\n"))
}

func renderNetwork(s NetStat, w int) string {
	lines := []string{sectionStyle.Render("NETWORK")}
	lines = append(lines,
		kv("↑ Send Rate ", rateHuman(s.SendRate)),
		kv("↓ Recv Rate ", rateHuman(s.RecvRate)),
		"",
		kv("Total Sent  ", bytesHuman(s.BytesSent)),
		kv("Total Recv  ", bytesHuman(s.BytesRecv)),
	)
	return panelStyle.Width(w).Render(strings.Join(lines, "\n"))
}

func renderGoRuntime(g GoRuntimeStat, l LoadStat, w int) string {
	lines := []string{
		sectionStyle.Render("GO RUNTIME") + dimStyle.Render("  — the program introspecting itself while it runs"),
		fmt.Sprintf("  %s  %s  %s",
			kv("Version   ", g.Version),
			kv("GOOS   ", g.GOOS),
			kv("GOARCH ", g.GOARCH),
		),
		fmt.Sprintf("  %s  %s  %s",
			kv("Goroutines", fmt.Sprintf("%d", g.NumGoroutine)),
			kv("NumCPU    ", fmt.Sprintf("%d", g.NumCPU)),
			kv("GC Cycles ", fmt.Sprintf("%d", g.NumGC)),
		),
		fmt.Sprintf("  %s  %s",
			kv("Heap Alloc", bytesHuman(g.HeapAlloc)),
			kv("Heap Sys  ", bytesHuman(g.HeapSys)),
		),
	}
	if l.Load1 > 0 || l.Load5 > 0 || l.Load15 > 0 {
		lines = append(lines, fmt.Sprintf("  %s  %s  %s",
			kv("Load  1m  ", fmt.Sprintf("%.2f", l.Load1)),
			kv("Load  5m  ", fmt.Sprintf("%.2f", l.Load5)),
			kv("Load 15m  ", fmt.Sprintf("%.2f", l.Load15)),
		))
	}
	return panelStyle.Width(w - 4).Render(strings.Join(lines, "\n"))
}

func renderFooter(m model, w int) string {
	h := m.stats.Host
	info := valueStyle.Render(h.Hostname) +
		dimStyle.Render("  ") +
		valueStyle.Render(h.Platform+" "+h.PlatformVersion) +
		dimStyle.Render("  uptime: ") + valueStyle.Render(uptimeHuman(h.Uptime)) +
		dimStyle.Render("  procs: ") + valueStyle.Render(fmt.Sprintf("%d", h.Procs))
	controls := dimStyle.Render("[↑/↓] scroll  [r] refresh  [q] quit")

	infoW := lipgloss.Width(info)
	controlsW := lipgloss.Width(controls)

	// If info + controls don't fit, show only controls so they're always visible.
	if w > 0 && 2+infoW+2+controlsW > w {
		return controls
	}

	gap := w - 2 - infoW - controlsW
	if gap < 1 {
		gap = 1
	}
	return "  " + info + strings.Repeat(" ", gap) + controls
}

// ── Helpers ───────────────────────────────────────────────────────────────────

func barLine(label string, pct float64, barW int) string {
	return fmt.Sprintf("  %s %s %s",
		labelStyle.Render(label),
		progressBar(pct, barW),
		valueStyle.Render(fmt.Sprintf("%5.1f%%", pct)),
	)
}

func kv(label, val string) string {
	return labelStyle.Render(label) + " " + valueStyle.Render(val)
}

func progressBar(pct float64, width int) string {
	if width < 1 {
		width = 1
	}
	filled := int(math.Round(pct / 100.0 * float64(width)))
	if filled > width {
		filled = width
	}
	if filled < 0 {
		filled = 0
	}

	clr := clrGreen
	if pct >= 90 {
		clr = clrRed
	} else if pct >= 70 {
		clr = clrYellow
	}

	return lipgloss.NewStyle().Foreground(clr).Render(strings.Repeat("█", filled)) +
		dimStyle.Render(strings.Repeat("░", width-filled))
}

func bytesHuman(b uint64) string {
	const unit = 1024
	if b < unit {
		return fmt.Sprintf("%d B", b)
	}
	div, exp := uint64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(b)/float64(div), "KMGTPE"[exp])
}

func rateHuman(bps float64) string {
	return bytesHuman(uint64(bps)) + "/s"
}

func uptimeHuman(s uint64) string {
	d := s / 86400
	h := (s % 86400) / 3600
	m := (s % 3600) / 60
	if d > 0 {
		return fmt.Sprintf("%dd %dh %dm", d, h, m)
	}
	if h > 0 {
		return fmt.Sprintf("%dh %dm", h, m)
	}
	return fmt.Sprintf("%dm", m)
}

// truncLeft truncates s from the left, keeping the rightmost max runes.
// A leading "…" signals that the string was cut.
func truncLeft(s string, max int) string {
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return "…" + string(runes[len(runes)-(max-1):])
}

// diskLabel turns a mount path into a human-readable label.
// "/" becomes "root", "/Volumes/Foo" becomes "Foo", etc.
func diskLabel(path string) string {
	if path == "/" {
		return "root"
	}
	name := filepath.Base(path)
	if len(name) > 14 {
		name = name[:13] + "…"
	}
	return name
}
