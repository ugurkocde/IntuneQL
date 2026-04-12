package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"charm.land/lipgloss/v2"

	tea "charm.land/bubbletea/v2"
	"github.com/ugurkocde/IntuneQL/internal/graph"
)

// exportJobPhase tracks the lifecycle of an export job.
type exportJobPhase int

const (
	phaseSelectReport exportJobPhase = iota
	phaseCreating
	phasePolling
	phaseDownloading
	phaseComplete
	phaseFailed
)

// ExportJobModel manages the export job lifecycle modal.
type ExportJobModel struct {
	active     bool
	phase      exportJobPhase
	reportName string
	jobID      string
	status     string
	resultPath string
	err        error
	width      int
	height     int
}

// --- Messages ---

// ExportJobStartMsg initiates an export job.
type ExportJobStartMsg struct {
	ReportName string
	Select     []string
	Filter     string
}

// ExportJobCreatedMsg is returned after the export job POST completes.
type ExportJobCreatedMsg struct {
	JobID string
	Error error
}

// ExportJobStatusMsg is returned after polling the job status.
type ExportJobStatusMsg struct {
	Status *graph.ExportJobStatus
	Error  error
}

// ExportJobDownloadedMsg is returned after the result is downloaded and saved.
type ExportJobDownloadedMsg struct {
	Path  string
	Error error
}

// ExportJobDoneMsg signals that the export job modal has been dismissed.
type ExportJobDoneMsg struct{}

// --- Constructor ---

// NewExportJob creates a new ExportJobModel.
func NewExportJob() ExportJobModel {
	return ExportJobModel{}
}

// --- Methods ---

// Start activates the export job modal in the creating phase.
func (m *ExportJobModel) Start(reportName string) {
	m.active = true
	m.phase = phaseCreating
	m.reportName = reportName
	m.jobID = ""
	m.status = ""
	m.resultPath = ""
	m.err = nil
}

// IsActive returns whether the modal is visible.
func (m ExportJobModel) IsActive() bool { return m.active }

// SetSize stores the terminal dimensions for layout.
func (m *ExportJobModel) SetSize(w, h int) {
	m.width = w
	m.height = h
}

// Update handles messages to progress through export job phases.
func (m ExportJobModel) Update(msg tea.Msg) (ExportJobModel, tea.Cmd) {
	if !m.active {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc":
			if m.phase == phaseComplete || m.phase == phaseFailed {
				m.active = false
				return m, func() tea.Msg { return ExportJobDoneMsg{} }
			}
		}

	case ExportJobStartMsg:
		m.active = true
		m.phase = phaseCreating
		m.reportName = msg.ReportName
		m.jobID = ""
		m.status = ""
		m.resultPath = ""
		m.err = nil
		return m, createExportJobCmd(msg)

	case ExportJobCreatedMsg:
		if msg.Error != nil {
			m.phase = phaseFailed
			m.err = msg.Error
			return m, nil
		}
		m.jobID = msg.JobID
		m.phase = phasePolling
		m.status = "notStarted"
		return m, pollExportJobCmd(m.jobID)

	case ExportJobStatusMsg:
		if msg.Error != nil {
			m.phase = phaseFailed
			m.err = msg.Error
			return m, nil
		}
		m.status = msg.Status.Status
		switch msg.Status.Status {
		case "completed":
			m.phase = phaseDownloading
			return m, downloadExportResultCmd(msg.Status.URL, m.reportName)
		case "failed":
			m.phase = phaseFailed
			m.err = fmt.Errorf("export job failed on server")
			return m, nil
		default:
			// Still in progress -- poll again after a delay.
			return m, pollAfterDelay(m.jobID, 3*time.Second)
		}

	case ExportJobDownloadedMsg:
		if msg.Error != nil {
			m.phase = phaseFailed
			m.err = msg.Error
			return m, nil
		}
		m.phase = phaseComplete
		m.resultPath = msg.Path
		return m, nil
	}

	return m, nil
}

// View renders the current phase of the export job modal.
func (m ExportJobModel) View() string {
	if !m.active {
		return ""
	}

	var content string

	switch m.phase {
	case phaseCreating:
		content = lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSurface).Italic(true).
			Render("Creating export job...")

	case phasePolling:
		statusText := m.status
		if statusText == "" {
			statusText = "unknown"
		}
		content = lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSurface).Italic(true).
			Render(fmt.Sprintf("Export in progress... (status: %s)", statusText))

	case phaseDownloading:
		content = lipgloss.NewStyle().Foreground(ColorAmber).Background(ColorSurface).Italic(true).
			Render("Downloading results...")

	case phaseComplete:
		content = lipgloss.NewStyle().Foreground(ColorGreen).Background(ColorSurface).
			Render(fmt.Sprintf("Export saved to %s", m.resultPath)) +
			"\n\n" +
			lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).
				Render("Press Esc to close")

	case phaseFailed:
		errMsg := "unknown error"
		if m.err != nil {
			errMsg = m.err.Error()
		}
		content = lipgloss.NewStyle().Foreground(ColorRed).Background(ColorSurface).
			Render(fmt.Sprintf("Export failed: %s", errMsg)) +
			"\n\n" +
			lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).
				Render("Press Esc to close")

	default:
		content = lipgloss.NewStyle().Foreground(ColorDim).Background(ColorSurface).
			Render("Initializing export...")
	}

	title := lipgloss.NewStyle().Bold(true).Foreground(ColorPurple).Background(ColorSurface).
		Render("Export Report Job")

	return StyleModal.
		Width(50).
		Render(title + "\n\n" + content)
}

// --- Commands ---

// createExportJobCmd returns a tea.Cmd that creates an export job.
func createExportJobCmd(msg ExportJobStartMsg) tea.Cmd {
	return func() tea.Msg {
		auth := graph.LoadAuthState()
		if auth == nil || auth.Token == "" {
			return ExportJobCreatedMsg{Error: fmt.Errorf("not authenticated")}
		}

		jobID, err := graph.CreateExportJob(auth.Token, msg.ReportName, msg.Select, msg.Filter, "csv")
		return ExportJobCreatedMsg{JobID: jobID, Error: err}
	}
}

// pollExportJobCmd returns a tea.Cmd that polls the export job status.
func pollExportJobCmd(jobID string) tea.Cmd {
	return func() tea.Msg {
		auth := graph.LoadAuthState()
		if auth == nil || auth.Token == "" {
			return ExportJobStatusMsg{Error: fmt.Errorf("not authenticated")}
		}

		status, err := graph.PollExportJob(auth.Token, jobID)
		return ExportJobStatusMsg{Status: status, Error: err}
	}
}

// pollAfterDelay returns a tea.Cmd that waits then polls again.
func pollAfterDelay(jobID string, delay time.Duration) tea.Cmd {
	return tea.Tick(delay, func(time.Time) tea.Msg {
		auth := graph.LoadAuthState()
		if auth == nil || auth.Token == "" {
			return ExportJobStatusMsg{Error: fmt.Errorf("not authenticated")}
		}

		status, err := graph.PollExportJob(auth.Token, jobID)
		return ExportJobStatusMsg{Status: status, Error: err}
	})
}

// downloadExportResultCmd returns a tea.Cmd that downloads and saves the export.
func downloadExportResultCmd(downloadURL, reportName string) tea.Cmd {
	return func() tea.Msg {
		data, err := graph.DownloadExportResult(downloadURL)
		if err != nil {
			return ExportJobDownloadedMsg{Error: err}
		}

		path, err := saveExportResult(data, reportName)
		if err != nil {
			return ExportJobDownloadedMsg{Error: err}
		}

		return ExportJobDownloadedMsg{Path: path}
	}
}

// saveExportResult saves the export data to ~/.intuneql/exports/.
func saveExportResult(data []byte, reportName string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("cannot determine home directory: %w", err)
	}

	dir := filepath.Join(home, ".intuneql", "exports")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", fmt.Errorf("cannot create exports directory: %w", err)
	}

	timestamp := time.Now().Format("20060102-150405")
	filename := fmt.Sprintf("%s-%s.csv", reportName, timestamp)
	path := filepath.Join(dir, filename)

	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", fmt.Errorf("cannot write export file: %w", err)
	}

	return path, nil
}
