package ui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"artist-os-audio/internal/analysis"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type tickMsg time.Time

type Model struct {
	result        analysis.Result
	sourceLabel   string
	width         int
	height        int
	cursor        int
	paused        bool
	reducedMotion bool
	noColor       bool
}

func NewModel(result analysis.Result, sourceLabel string, reducedMotion bool, noColor bool) Model {
	return Model{
		result:        result,
		sourceLabel:   sourceLabel,
		reducedMotion: reducedMotion,
		noColor:       noColor,
	}
}

func (m Model) Init() tea.Cmd {
	return tickCmd(m.tickRate())
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return m, tea.Quit
		case " ":
			m.paused = !m.paused
			return m, tickCmd(m.tickRate())
		case "left", "h":
			if m.cursor > 0 {
				m.cursor--
			}
			return m, nil
		case "right", "l":
			if m.cursor < len(m.result.Frames)-1 {
				m.cursor++
			}
			return m, nil
		case "r":
			m.cursor = 0
			m.paused = false
			return m, tickCmd(m.tickRate())
		}
	case tickMsg:
		if !m.paused && m.cursor < len(m.result.Frames)-1 {
			m.cursor++
		}
		return m, tickCmd(m.tickRate())
	}

	return m, nil
}

func (m Model) View() string {
	if len(m.result.Frames) == 0 {
		return "No analysis frames available.\n"
	}

	width := m.width
	if width <= 0 {
		width = 108
	}

	current := m.result.Frames[m.cursor]
	header := m.renderHeader(current)
	left := m.box("Current Frame", m.renderSummary(current))
	right := m.box("Metric Bars", m.renderMetricBars(current.Metrics))
	charts := m.box("Live Diagrams", m.renderCharts(maxInt(48, width-20)))
	hotspots := m.box("Hot Segments", m.renderHotSpots())
	accessibility := m.box("Accessibility", m.renderAccessibilityNotes())

	top := lipgloss.JoinHorizontal(lipgloss.Top, left, right)
	if width < 120 {
		top = lipgloss.JoinVertical(lipgloss.Left, left, right)
	}

	return lipgloss.JoinVertical(
		lipgloss.Left,
		header,
		top,
		charts,
		hotspots,
		accessibility,
	)
}

func (m Model) renderHeader(current analysis.Frame) string {
	status := "playing"
	if m.paused {
		status = "paused"
	}

	text := fmt.Sprintf(
		"artist-os-audio  |  source: %s  |  status: %s  |  frame %d/%d  |  time %s  |  q quit  space pause  arrows scrub",
		m.sourceLabel,
		status,
		current.Index+1,
		len(m.result.Frames),
		analysis.FormatTimestamp(current.StartSec),
	)

	if m.noColor {
		return text
	}

	return lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("230")).
		Background(lipgloss.Color("24")).
		Padding(0, 1).
		Render(text)
}

func (m Model) renderSummary(current analysis.Frame) string {
	lines := []string{
		fmt.Sprintf("Duration: %s", analysis.FormatTimestamp(m.result.DurationSec)),
		fmt.Sprintf("BPM estimate: %.1f", m.result.BPM),
		fmt.Sprintf("Sample rate: %d Hz", m.result.SampleRate),
		fmt.Sprintf("Current window: %s -> %s", analysis.FormatTimestamp(current.StartSec), analysis.FormatTimestamp(current.EndSec)),
		fmt.Sprintf("Dominant dimension: %s", current.Metrics.DominantDimension()),
		fmt.Sprintf("Average hotness: %.2f", m.result.Average.Hotness),
		fmt.Sprintf("Peak hotness: %.2f", m.result.Peak.Hotness),
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderMetricBars(metrics analysis.Metrics) string {
	rows := metrics.Rows()
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, fmt.Sprintf("%-18s %s %.2f", row.Label, progressBar(row.Value, 18, m.noColor), row.Value))
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderCharts(width int) string {
	hotness := make([]float64, len(m.result.Frames))
	bass := make([]float64, len(m.result.Frames))
	beat := make([]float64, len(m.result.Frames))
	flux := make([]float64, len(m.result.Frames))

	for i, frame := range m.result.Frames {
		hotness[i] = frame.Metrics.Hotness
		bass[i] = frame.Metrics.BassEnergy
		beat[i] = frame.Metrics.BeatStrength
		flux[i] = frame.Metrics.SpectralFlux
	}

	lines := []string{
		renderSparkline("Hotness", hotness, width, m.cursor, true, m.noColor),
		renderSparkline("Bass", bass, width, m.cursor, false, m.noColor),
		renderSparkline("Beat", beat, width, m.cursor, false, m.noColor),
		renderSparkline("Flux", flux, width, m.cursor, false, m.noColor),
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderHotSpots() string {
	if len(m.result.HotSpots) == 0 {
		return "No hot segments detected."
	}
	lines := make([]string, 0, len(m.result.HotSpots))
	for i, spot := range m.result.HotSpots {
		lines = append(
			lines,
			fmt.Sprintf(
				"%d. %s -> %s  |  hotness %.2f  |  dominant %s",
				i+1,
				analysis.FormatTimestamp(spot.StartSec),
				analysis.FormatTimestamp(spot.EndSec),
				spot.Hotness,
				spot.Dominant,
			),
		)
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderAccessibilityNotes() string {
	lines := []string{
		"All diagrams are mirrored by labeled text above.",
		"Use -screen-reader for a linear no-ANSI report.",
		"Use -reduced-motion to slow the playback loop.",
		"Use -no-color when color contrast cannot be trusted.",
	}
	return strings.Join(lines, "\n")
}

func (m Model) box(title string, body string) string {
	if m.noColor {
		return lipgloss.NewStyle().
			Margin(0, 2, 1, 0).
			Render("[" + title + "]\n" + body)
	}

	return lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("63")).
		Padding(0, 1).
		Margin(0, 1, 1, 0).
		Render(title + "\n" + body)
}

func (m Model) tickRate() time.Duration {
	if m.reducedMotion {
		return 220 * time.Millisecond
	}
	return 80 * time.Millisecond
}

func tickCmd(delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func progressBar(value float64, width int, noColor bool) string {
	if width < 4 {
		width = 4
	}
	filled := int(math.Round(clamp01(value) * float64(width)))
	if filled > width {
		filled = width
	}
	fullChar := "█"
	emptyChar := "·"
	if noColor {
		fullChar = "#"
		emptyChar = "-"
	}
	return strings.Repeat(fullChar, filled) + strings.Repeat(emptyChar, width-filled)
}

func renderSparkline(label string, values []float64, width int, cursor int, showPointer bool, noColor bool) string {
	seriesWidth := maxInt(16, width-len(label)-3)
	compressed, pointerIndex := compress(values, seriesWidth, cursor)
	glyphs := []rune("▁▂▃▄▅▆▇█")
	if noColor {
		glyphs = []rune(".:-=+*#@")
	}

	var line strings.Builder
	line.WriteString(fmt.Sprintf("%-8s ", label))
	for _, value := range compressed {
		index := int(math.Round(clamp01(value) * float64(len(glyphs)-1)))
		line.WriteRune(glyphs[index])
	}

	if !showPointer {
		return line.String()
	}

	pointer := fmt.Sprintf("%-8s %s^", "", strings.Repeat(" ", pointerIndex))
	return line.String() + "\n" + pointer
}

func compress(values []float64, width int, cursor int) ([]float64, int) {
	if len(values) == 0 {
		return make([]float64, width), 0
	}
	if len(values) == 1 {
		return []float64{values[0]}, 0
	}
	if width >= len(values) {
		clamped := minInt(cursor, len(values)-1)
		return append([]float64(nil), values...), clamped
	}

	compressed := make([]float64, width)
	for bucket := 0; bucket < width; bucket++ {
		start := int(float64(bucket) * float64(len(values)) / float64(width))
		end := int(float64(bucket+1) * float64(len(values)) / float64(width))
		if end <= start {
			end = start + 1
		}
		if end > len(values) {
			end = len(values)
		}
		sum := 0.0
		for _, value := range values[start:end] {
			sum += value
		}
		compressed[bucket] = sum / float64(end-start)
	}
	pointerIndex := int(float64(minInt(cursor, len(values)-1)) / float64(len(values)-1) * float64(width-1))
	return compressed, pointerIndex
}

func clamp01(value float64) float64 {
	if value < 0 {
		return 0
	}
	if value > 1 {
		return 1
	}
	return value
}

func minInt(a int, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a int, b int) int {
	if a > b {
		return a
	}
	return b
}
