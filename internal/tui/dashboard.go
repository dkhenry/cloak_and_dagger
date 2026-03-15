package tui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type BenchmarkStatus int

const (
	StatusStarting BenchmarkStatus = iota
	StatusRunning
	StatusStopping
	StatusCompleted
	StatusError
)

type OperationSample struct {
	Sequence   int64
	Timestamp  time.Time
	Operation  string
	Token      string
	Data       string
	Latency    time.Duration
	ReturnCode int
}

// Metrics represents the current state of the benchmark to be displayed
type Metrics struct {
	Status        BenchmarkStatus
	Elapsed       time.Duration
	TotalTime     time.Duration
	TotalRequests int64
	TotalErrors   int64
	RPS           float64
	RPSHistory    []float64
	LatencyAvg    time.Duration
	LatencyP95    time.Duration
	LatencyP99    time.Duration
	CPUUsage      float64
	JVMHeap       float64
	JVMNonHeap    float64
	Operations    []OperationSample
	Error         error
}

type model struct {
	metrics Metrics
	spinner spinner.Model
	prog    progress.Model
	quit    bool
	width   int
	height  int
}

type MetricsMsg Metrics

func initialModel(duration time.Duration) model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	return model{
		metrics: Metrics{
			Status:    StatusStarting,
			TotalTime: duration,
		},
		spinner: s,
		prog:    progress.New(progress.WithDefaultGradient()),
	}
}

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			m.quit = true
			return m, tea.Quit
		}
	case MetricsMsg:
		m.metrics = Metrics(msg)
		if m.metrics.Status == StatusCompleted || m.metrics.Status == StatusError {
			return m, tea.Quit
		}
		return m, nil
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil
	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) View() string {
	if m.quit {
		return "Benchmark cancelled.\n"
	}

	var statusStr string
	switch m.metrics.Status {
	case StatusStarting:
		statusStr = m.spinner.View() + " Starting benchmark..."
	case StatusRunning:
		statusStr = m.spinner.View() + " Running benchmark..."
	case StatusStopping:
		statusStr = m.spinner.View() + " Stopping benchmark..."
	case StatusCompleted:
		statusStr = "✓ Benchmark completed."
	case StatusError:
		statusStr = fmt.Sprintf("✗ Benchmark failed: %v", m.metrics.Error)
	}

	percent := completionPercent(m.metrics.Elapsed, m.metrics.TotalTime)
	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Render("Keycloak Benchmark Dashboard")

	width := m.width
	if width <= 0 {
		width = 120
	}
	height := m.height
	if height <= 0 {
		height = 32
	}

	summaryWidth := 36
	if width < 90 {
		summaryWidth = 30
	}
	if summaryWidth > width-20 {
		summaryWidth = maxInt(24, width/3)
	}
	chartWidth := maxInt(24, width-summaryWidth-5)
	chartHeight := 6
	tableRows := maxInt(6, height-18)

	topRow := lipgloss.JoinHorizontal(
		lipgloss.Top,
		renderSummaryPane(m.metrics, m.spinner, m.prog, percent, summaryWidth),
		"  ",
		renderChartPane(m.metrics, chartWidth, chartHeight),
	)

	return strings.Join([]string{
		header,
		statusStr,
		"",
		topRow,
		"",
		renderOperationsPane(m.metrics, width, tableRows),
		"",
		"(press q or ctrl+c to quit)",
	}, "\n") + "\n"
}

// RunDashboard starts the TUI dashboard and returns a channel to send metric updates
func RunDashboard(duration time.Duration) (chan<- MetricsMsg, <-chan error) {
	metricsChan := make(chan MetricsMsg, 10)
	errChan := make(chan error, 1)

	p := tea.NewProgram(initialModel(duration))

	go func() {
		for msg := range metricsChan {
			p.Send(msg)
		}
	}()

	go func() {
		_, err := p.Run()
		errChan <- err
		close(errChan)
	}()

	return metricsChan, errChan
}

func renderSummaryPane(metrics Metrics, s spinner.Model, prog progress.Model, percent float64, width int) string {
	statusIcon := s.View()
	if metrics.Status == StatusCompleted {
		statusIcon = "✓"
	}
	if metrics.Status == StatusError {
		statusIcon = "✗"
	}

	lines := []string{
		lipgloss.NewStyle().Bold(true).Render("Progress & Counters"),
		fmt.Sprintf("%s  %.1f%%", statusIcon, percent*100),
		fmt.Sprintf("Time:      %s / %s", metrics.Elapsed.Round(time.Second), metrics.TotalTime.Round(time.Second)),
		prog.ViewAs(percent),
		fmt.Sprintf("Requests:  %d", metrics.TotalRequests),
		fmt.Sprintf("Errors:    %d", metrics.TotalErrors),
		fmt.Sprintf("RPS:       %.2f", metrics.RPS),
		fmt.Sprintf("P95:       %v", metrics.LatencyP95),
		fmt.Sprintf("P99:       %v", metrics.LatencyP99),
	}

	return lipgloss.NewStyle().
		Width(width).
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

func renderChartPane(metrics Metrics, width, chartHeight int) string {
	minValue, maxValue := chartBounds(metrics.RPSHistory)

	lines := []string{
		lipgloss.NewStyle().Bold(true).Render("Requests / Second"),
		fmt.Sprintf("Current: %.2f req/s   Scale: %.2f-%.2f req/s", metrics.RPS, minValue, maxValue),
		renderLineChart(metrics.RPSHistory, width-4, chartHeight),
	}

	return lipgloss.NewStyle().
		Width(width).
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

func renderOperationsPane(metrics Metrics, width, rows int) string {
	innerWidth := maxInt(60, width-4)
	seqWidth := 6
	opWidth := 10
	tokenWidth := 18
	latencyWidth := 10
	codeWidth := 6
	dataWidth := maxInt(18, innerWidth-seqWidth-opWidth-tokenWidth-latencyWidth-codeWidth-13)

	lines := []string{
		lipgloss.NewStyle().Bold(true).Render("Recent Operations"),
		fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s %-*s", seqWidth, "#", opWidth, "Operation", tokenWidth, "Token", dataWidth, "Data", latencyWidth, "Latency", codeWidth, "Code"),
		strings.Repeat("─", maxInt(20, minInt(innerWidth, seqWidth+opWidth+tokenWidth+dataWidth+latencyWidth+codeWidth+5))),
	}

	start := 0
	if len(metrics.Operations) > rows {
		start = len(metrics.Operations) - rows
	}

	for _, op := range metrics.Operations[start:] {
		code := "-"
		if op.ReturnCode != 0 {
			code = fmt.Sprintf("%d", op.ReturnCode)
		}
		lines = append(lines, fmt.Sprintf(
			"%-*s %-*s %-*s %-*s %-*s %-*s",
			seqWidth, fitString(fmt.Sprintf("%d", op.Sequence), seqWidth),
			opWidth, fitString(op.Operation, opWidth),
			tokenWidth, fitString(op.Token, tokenWidth),
			dataWidth, fitString(op.Data, dataWidth),
			latencyWidth, fitString(op.Latency.String(), latencyWidth),
			codeWidth, fitString(code, codeWidth),
		))
	}

	for len(lines) < rows+3 {
		lines = append(lines, "")
	}

	return lipgloss.NewStyle().
		Width(width).
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1).
		Render(strings.Join(lines, "\n"))
}

func renderLineChart(values []float64, width, height int) string {
	if width <= 0 || height <= 0 {
		return ""
	}
	if len(values) == 0 {
		values = []float64{0}
	}

	pointCount := chartPointCount(width)
	series := resample(values, pointCount)
	minValue, maxValue := chartBounds(series)
	valueRange := maxValue - minValue
	if valueRange <= 0 {
		valueRange = 1
	}

	grid := make([][]rune, height)
	for y := range grid {
		grid[y] = make([]rune, width)
		for x := range grid[y] {
			grid[y][x] = ' '
		}
	}

	type chartPoint struct {
		x int
		y int
	}

	points := make([]chartPoint, len(series))
	for i, value := range series {
		level := int(math.Round(((value - minValue) / valueRange) * float64(height-1)))
		y := height - 1 - level
		if y < 0 {
			y = 0
		}
		if y >= height {
			y = height - 1
		}
		x := 0
		if len(series) > 1 {
			x = int(math.Round(float64(i) * float64(width-1) / float64(len(series)-1)))
		}
		points[i] = chartPoint{x: x, y: y}
	}

	for x := 1; x < len(points); x++ {
		drawSegment(grid, points[x-1].x, points[x-1].y, points[x].x, points[x].y)
	}

	for _, point := range points {
		grid[point.y][point.x] = '●'
	}

	lines := make([]string, height)
	for y := range grid {
		lines[y] = string(grid[y])
	}
	return strings.Join(lines, "\n")
}

func chartPointCount(width int) int {
	if width <= 0 {
		return 0
	}

	count := width / 5
	if count < 6 {
		count = 6
	}
	if count > 16 {
		count = 16
	}

	return count
}

func chartBounds(values []float64) (float64, float64) {
	if len(values) == 0 {
		return 0, 1
	}

	minValue := values[0]
	maxValue := values[0]
	for _, value := range values[1:] {
		if value < minValue {
			minValue = value
		}
		if value > maxValue {
			maxValue = value
		}
	}

	padding := (maxValue - minValue) * 0.15
	if padding < 0.5 {
		padding = 0.5
	}
	minValue -= padding
	maxValue += padding
	if minValue < 0 {
		minValue = 0
	}
	if maxValue <= minValue {
		maxValue = minValue + 1
	}
	return minValue, maxValue
}

func drawSegment(grid [][]rune, x0, y0, x1, y1 int) {
	dx := absInt(x1 - x0)
	sx := -1
	if x0 < x1 {
		sx = 1
	}
	dy := -absInt(y1 - y0)
	sy := -1
	if y0 < y1 {
		sy = 1
	}
	err := dx + dy

	for {
		if grid[y0][x0] == ' ' {
			grid[y0][x0] = '•'
		}
		if x0 == x1 && y0 == y1 {
			return
		}
		e2 := 2 * err
		if e2 >= dy {
			err += dy
			x0 += sx
		}
		if e2 <= dx {
			err += dx
			y0 += sy
		}
	}
}

func resample(values []float64, width int) []float64 {
	if width <= 0 {
		return nil
	}
	if len(values) == 1 {
		out := make([]float64, width)
		for i := range out {
			out[i] = values[0]
		}
		return out
	}

	out := make([]float64, width)
	denominator := maxInt(1, width-1)
	for i := 0; i < width; i++ {
		index := int(math.Round(float64(i) * float64(len(values)-1) / float64(denominator)))
		if index < 0 {
			index = 0
		}
		if index >= len(values) {
			index = len(values) - 1
		}
		out[i] = values[index]
	}
	return out
}

func fitString(value string, width int) string {
	if width <= 0 {
		return ""
	}
	runes := []rune(value)
	if len(runes) <= width {
		return value
	}
	if width == 1 {
		return string(runes[:1])
	}
	return string(runes[:width-1]) + "…"
}

func completionPercent(elapsed, total time.Duration) float64 {
	if total <= 0 {
		return 0
	}
	percent := float64(elapsed) / float64(total)
	if percent < 0 {
		return 0
	}
	if percent > 1 {
		return 1
	}
	return percent
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func absInt(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
