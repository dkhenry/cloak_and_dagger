package tui

import (
	"fmt"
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

// Metrics represents the current state of the benchmark to be displayed
type Metrics struct {
	Status      BenchmarkStatus
	Elapsed     time.Duration
	TotalTime   time.Duration
	RPS         float64
	LatencyAvg  time.Duration
	LatencyP95  time.Duration
	LatencyP99  time.Duration
	CPUUsage    float64
	JVMHeap     float64 // in MB
	JVMNonHeap  float64 // in MB
	Error       error
}

type model struct {
	metrics Metrics
	spinner spinner.Model
	prog    progress.Model
	quit    bool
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

	percent := float64(m.metrics.Elapsed) / float64(m.metrics.TotalTime)
	if percent > 1.0 {
		percent = 1.0
	}

	header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205")).Render("Keycloak Benchmark Dashboard")

	metricsView := fmt.Sprintf(`
%s

Time:     %s / %s
%s

Workload
  RPS:         %.2f req/s
  Latency Avg: %v
  Latency P95: %v
  Latency P99: %v

System
  CPU:         %.2f%%
  JVM Heap:    %.2f MB
  JVM Non-Heap:%.2f MB
`,
		header,
		m.metrics.Elapsed.Round(time.Second),
		m.metrics.TotalTime.Round(time.Second),
		m.prog.ViewAs(percent),
		m.metrics.RPS,
		m.metrics.LatencyAvg,
		m.metrics.LatencyP95,
		m.metrics.LatencyP99,
		m.metrics.CPUUsage,
		m.metrics.JVMHeap,
		m.metrics.JVMNonHeap,
	)

	return fmt.Sprintf("%s\n%s\n\n(press q or ctrl+c to quit)\n", statusStr, metricsView)
}

// RunDashboard starts the TUI dashboard and returns a channel to send metric updates
func RunDashboard(duration time.Duration) (chan<- MetricsMsg, <-chan error) {
	metricsChan := make(chan MetricsMsg, 10)
	errChan := make(chan error, 1)

	p := tea.NewProgram(initialModel(duration))

	// Goroutine to forward channel messages to Bubble Tea
	go func() {
		for msg := range metricsChan {
			p.Send(msg)
		}
	}()

	// Goroutine to run the program
	go func() {
		_, err := p.Run()
		errChan <- err
		close(errChan)
	}()

	return metricsChan, errChan
}
