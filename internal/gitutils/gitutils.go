package gitutils

import (
	"errors"
	"os/exec"
	"path/filepath"
	"strings"
)

// CheckIfGitRepo checks whether path is inside a Git working tree and returns
// the repository's top-level root directory when found.
func CheckIfGitRepo(path string) (bool, string) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	cmd.Dir = path
	out, err := cmd.Output()
	if err != nil {
		return false, path
	}

	repoRoot := strings.TrimSpace(string(out))
	if repoRoot == "" {
		return false, path
	}
	return true, filepath.Clean(repoRoot)
}

// IsGitInstalled checks if Git is installed and available on PATH.
func IsGitInstalled() bool {
	return exec.Command("git", "--version").Run() == nil
}

// IsPathIgnored reports whether path is ignored by Git relative to repoRoot.
func IsPathIgnored(repoRoot, path string) (bool, error) {
	relPath, err := filepath.Rel(repoRoot, path)
	if err != nil {
		return false, err
	}
	relPath = filepath.ToSlash(relPath)
	if relPath == "." || relPath == "" {
		return false, nil
	}

	cmd := exec.Command("git", "check-ignore", "-q", "--", relPath)
	cmd.Dir = repoRoot
	err = cmd.Run()
	if err == nil {
		return true, nil
	}

	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return false, nil
	}
	return false, err
}
