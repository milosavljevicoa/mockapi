package tui

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	tea "charm.land/bubbletea/v2"
)

const defaultEditor = "vi"

// editorSession lets the user edit text in their own editor. It implements
// tea.ExecCommand instead of using tea.ExecProcess, so that its temporary file
// exists only while Run does.
type editorSession struct {
	text   string // replaced by the edited text when Run succeeds
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer
}

var _ tea.ExecCommand = (*editorSession)(nil)

func (s *editorSession) SetStdin(r io.Reader)  { s.stdin = r }
func (s *editorSession) SetStdout(w io.Writer) { s.stdout = w }
func (s *editorSession) SetStderr(w io.Writer) { s.stderr = w }

func (s *editorSession) Run() (err error) {
	// A directory of its own also catches the backup files that editors leave.
	dir, err := os.MkdirTemp("", "mockapi-")
	if err != nil {
		return fmt.Errorf("cannot create a temporary directory: %w", err)
	}
	defer func() { err = errors.Join(err, os.RemoveAll(dir)) }()

	file := filepath.Join(dir, "response-body.json")
	if err := os.WriteFile(file, []byte(s.text), 0o600); err != nil {
		return fmt.Errorf("cannot write the temporary file: %w", err)
	}
	if err := s.runEditor(file); err != nil {
		return err
	}
	edited, err := os.ReadFile(file)
	if err != nil {
		return fmt.Errorf("cannot read the edited text: %w", err)
	}
	s.text = string(edited)
	return nil
}

func (s *editorSession) runEditor(file string) error {
	editor := strings.TrimSpace(os.Getenv("EDITOR"))
	if editor == "" {
		editor = defaultEditor
	}
	// The shell splits values such as "code --wait" and handles their quotes.
	cmd := exec.Command("sh", "-c", editor+` "$1"`, "sh", file)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = s.stdin, s.stdout, s.stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("editor %q failed: %w", editor, err)
	}
	return nil
}
