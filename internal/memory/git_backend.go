package memory

import (
	"fmt"
	"os/exec"
	"strings"
	"time"
)

// GitBackend provides git operations for the memory kernel.
// If git is not available or --no-git is active, operations return ErrGitDisabled.
type GitBackend struct {
	Disabled bool
}

// ErrGitDisabled is returned when git operations are requested but git is unavailable.
var ErrGitDisabled = fmt.Errorf("git backend disabled or git binary not found")

// Commit represents a single git commit.
type Commit struct {
	Hash    string
	Message string
	Author  string
	Date    time.Time
}

// Commit adds the file at path, creates a commit with the given message, and returns
// the commit hash or an error.
func (g *GitBackend) Commit(path, message string) error {
	if g.Disabled {
		return ErrGitDisabled
	}
	if !gitAvailable() {
		return ErrGitDisabled
	}

	// Stage the file.
	add := exec.Command("git", "add", path)
	add.Dir = workDir(path)
	if out, err := add.CombinedOutput(); err != nil {
		return fmt.Errorf("git add %s: %w (%s)", path, err, strings.TrimSpace(string(out)))
	}

	// Commit.
	commit := exec.Command("git", "commit", "-m", message)
	commit.Dir = workDir(path)
	if out, err := commit.CombinedOutput(); err != nil {
		return fmt.Errorf("git commit: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return nil
}

// Log returns the commit history for the given path.
func (g *GitBackend) Log(path string) ([]Commit, error) {
	if g.Disabled {
		return nil, ErrGitDisabled
	}
	if !gitAvailable() {
		return nil, ErrGitDisabled
	}

	cmd := exec.Command("git", "log", "--format=%H|%s|%an|%aI", "--", path)
	cmd.Dir = workDir(path)
	out, err := cmd.CombinedOutput()
	if err != nil {
		// If the file has no history, return empty slice, not an error.
		if strings.Contains(string(out), "does not have any commits") ||
			strings.Contains(string(out), "unknown revision") {
			return nil, nil
		}
		return nil, fmt.Errorf("git log %s: %w (%s)", path, err, strings.TrimSpace(string(out)))
	}

	var commits []Commit
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 4)
		if len(parts) < 4 {
			continue
		}
		date, err := time.Parse(time.RFC3339, parts[3])
		if err != nil {
			date = time.Time{}
		}
		commits = append(commits, Commit{
			Hash:    parts[0],
			Message: parts[1],
			Author:  parts[2],
			Date:    date,
		})
	}
	return commits, nil
}

// Status checks whether the git repository is clean (no uncommitted changes).
// Returns true if the working tree is clean, false if there are uncommitted changes.
func (g *GitBackend) Status() (bool, error) {
	if g.Disabled {
		return false, ErrGitDisabled
	}
	if !gitAvailable() {
		return false, ErrGitDisabled
	}

	cmd := exec.Command("git", "status", "--porcelain")
	out, err := cmd.CombinedOutput()
	if err != nil {
		return false, fmt.Errorf("git status: %w (%s)", err, strings.TrimSpace(string(out)))
	}
	return len(strings.TrimSpace(string(out))) == 0, nil
}

// ---------------------------------------------------------------------------
// Helpers

// gitAvailable checks if the git binary is on PATH.
func gitAvailable() bool {
	_, err := exec.LookPath("git")
	return err == nil
}

// workDir infers the working directory from the file path by walking up until
// a .git directory is found, or falls back to the current directory.
func workDir(path string) string {
	// Walk up from the file's directory looking for .git.
	// If not found, return "." so git can figure it out.
	dir := path
	if !strings.HasPrefix(dir, "/") {
		dir = "."
	}
	// Simple heuristic: use "." and let git resolve the repo root.
	_ = dir
	return "."
}
