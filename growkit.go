package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Version information (set by GoReleaser via ldflags)
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

// Styles
var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#7C3AED")).
			MarginBottom(1)

	successStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#10B981"))

	errorStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("#EF4444"))

	infoStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#6B7280"))

	stepStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#3B82F6"))

	promptStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("#F59E0B"))
)

// State represents the current state of the application
type state int

const (
	stateInput state = iota
	stateProcessing
	stateDone
	stateError
)

// Model represents the application model
type model struct {
	textInput   textinput.Model
	state       state
	starterRepo string
	repoName    string
	steps       []string
	err         error
}

// Messages
type stepMsg string
type doneMsg struct{}
type errMsg struct{ err error }

func initialModel(starterRepo string) model {
	ti := textinput.New()
	ti.Placeholder = "my-awesome-project"
	ti.Focus()
	ti.CharLimit = 100
	ti.Width = 40

	return model{
		textInput:   ti,
		state:       stateInput,
		starterRepo: starterRepo,
		steps:       []string{},
	}
}

func (m model) Init() tea.Cmd {
	return textinput.Blink
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			return m, tea.Quit
		case tea.KeyEnter:
			if m.state == stateInput && m.textInput.Value() != "" {
				m.repoName = m.textInput.Value()
				m.state = stateProcessing
				return m, m.initializeRepository()
			}
			if m.state == stateDone || m.state == stateError {
				return m, tea.Quit
			}
		}

	case stepMsg:
		m.steps = append(m.steps, string(msg))
		return m, nil

	case doneMsg:
		m.state = stateDone
		return m, nil

	case errMsg:
		m.state = stateError
		m.err = msg.err
		return m, nil
	}

	if m.state == stateInput {
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	}

	return m, nil
}

func (m model) View() string {
	var b strings.Builder

	b.WriteString(titleStyle.Render("🌱 Growkit - Git Repository Initializer"))
	b.WriteString("\n\n")

	switch m.state {
	case stateInput:
		b.WriteString(promptStyle.Render("Enter the name for your new repository:"))
		b.WriteString("\n\n")
		b.WriteString(m.textInput.View())
		b.WriteString("\n\n")
		b.WriteString(infoStyle.Render("Press Enter to continue, Esc to quit"))

	case stateProcessing, stateDone:
		b.WriteString(infoStyle.Render(fmt.Sprintf("Starter repo: %s", m.starterRepo)))
		b.WriteString("\n\n")

		for _, step := range m.steps {
			b.WriteString(stepStyle.Render("  • " + step))
			b.WriteString("\n")
		}

		if m.state == stateDone {
			b.WriteString("\n")
			b.WriteString(successStyle.Render("✓ Repository initialized successfully!"))
			b.WriteString("\n\n")
			b.WriteString(infoStyle.Render(fmt.Sprintf("cd %s && git branch", m.repoName)))
			b.WriteString("\n\n")
			b.WriteString(infoStyle.Render("Press Enter or Esc to exit"))
		}

	case stateError:
		for _, step := range m.steps {
			b.WriteString(stepStyle.Render("  • " + step))
			b.WriteString("\n")
		}
		b.WriteString("\n")
		b.WriteString(errorStyle.Render("✗ Error: " + m.err.Error()))
		b.WriteString("\n\n")
		b.WriteString(infoStyle.Render("Press Enter or Esc to exit"))
	}

	return b.String()
}

func (m model) initializeRepository() tea.Cmd {
	return func() tea.Msg {
		// Step 1: Create directory
		if err := os.MkdirAll(m.repoName, 0755); err != nil {
			return errMsg{fmt.Errorf("failed to create directory: %w", err)}
		}

		repoPath, err := filepath.Abs(m.repoName)
		if err != nil {
			return errMsg{fmt.Errorf("failed to get absolute path: %w", err)}
		}

		// Step 2: Initialize git repository
		if err := runGitCommand(repoPath, "init"); err != nil {
			return errMsg{fmt.Errorf("failed to initialize git repository: %w", err)}
		}

		// Step 3: Add starter remote
		if err := runGitCommand(repoPath, "remote", "add", "starter", m.starterRepo); err != nil {
			return errMsg{fmt.Errorf("failed to add starter remote: %w", err)}
		}

		// Step 4: Fetch from starter remote (develop branch)
		if err := runGitCommand(repoPath, "fetch", "starter", "develop"); err != nil {
			return errMsg{fmt.Errorf("failed to fetch from starter remote: %w", err)}
		}

		// Step 5: Create local "starter" branch tracking "starter/develop"
		if err := runGitCommand(repoPath, "branch", "starter", "starter/develop"); err != nil {
			return errMsg{fmt.Errorf("failed to create starter branch: %w", err)}
		}

		// Set up tracking
		if err := runGitCommand(repoPath, "branch", "--set-upstream-to=starter/develop", "starter"); err != nil {
			return errMsg{fmt.Errorf("failed to set upstream for starter branch: %w", err)}
		}

		// Step 6: Create develop branch from starter and checkout
		if err := runGitCommand(repoPath, "branch", "develop", "starter"); err != nil {
			return errMsg{fmt.Errorf("failed to create develop branch: %w", err)}
		}

		if err := runGitCommand(repoPath, "checkout", "develop"); err != nil {
			return errMsg{fmt.Errorf("failed to checkout develop branch: %w", err)}
		}

		return doneMsg{}
	}
}

func runGitCommand(repoPath string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoPath
	cmd.Stdout = nil
	cmd.Stderr = nil

	return cmd.Run()
}

func getStarterRepo() string {
	// Check environment variable first
	envRepo := os.Getenv("GROWKIT_STARTER_REPO")

	// Parse command line flags
	flagRepo := flag.String("starter-repo", "", "URL of the starter repository (overrides GROWKIT_STARTER_REPO)")
	showVersion := flag.Bool("version", false, "Print version information and exit")
	flag.Parse()

	// Handle version flag
	if *showVersion {
		fmt.Printf("growkit %s\n", version)
		fmt.Printf("  commit: %s\n", commit)
		fmt.Printf("  built:  %s\n", date)
		os.Exit(0)
	}

	// Priority: flag > env > default
	if *flagRepo != "" {
		return *flagRepo
	}
	if envRepo != "" {
		return envRepo
	}

	// No default - must be specified
	fmt.Println(errorStyle.Render("Error: No starter repository specified."))
	fmt.Println(infoStyle.Render("Please set GROWKIT_STARTER_REPO environment variable or use -starter-repo flag."))
	fmt.Println()
	fmt.Println(infoStyle.Render("Example:"))
	fmt.Println(infoStyle.Render("  export GROWKIT_STARTER_REPO=https://github.com/user/starter-template.git"))
	fmt.Println(infoStyle.Render("  growkit"))
	fmt.Println()
	fmt.Println(infoStyle.Render("Or:"))
	fmt.Println(infoStyle.Render("  growkit -starter-repo=https://github.com/user/starter-template.git"))
	os.Exit(1)
	return ""
}

func main() {
	starterRepo := getStarterRepo()

	p := tea.NewProgram(initialModel(starterRepo))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Error running program: %v\n", err)
		os.Exit(1)
	}
}
