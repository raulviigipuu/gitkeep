package gitkeep

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/raulviigipuu/gitkeep/internal/gitutils"
	"github.com/raulviigipuu/gitkeep/internal/logx"
)

// ManageGitkeepFiles ensures empty non-ignored directories under targetPath
// contain a .gitkeep file and removes .gitkeep from non-empty directories.
func ManageGitkeepFiles(targetPath string) error {
	absTarget, err := filepath.Abs(targetPath)
	if err != nil {
		return err
	}

	isRepo, repoRoot := gitutils.CheckIfGitRepo(absTarget)
	if !isRepo {
		return fmt.Errorf("path %s is not inside a Git repository", absTarget)
	}

	return checkAndManageDirectory(absTarget, repoRoot)
}

func checkAndManageDirectory(currentPath, repoRoot string) error {
	// Skip the .git metadata directory on all platforms.
	relPath, err := filepath.Rel(repoRoot, currentPath)
	if err != nil {
		return err
	}
	relPath = filepath.ToSlash(relPath)
	lowerPath := strings.ToLower(relPath)
	if lowerPath == ".git" || strings.HasPrefix(lowerPath, ".git/") {
		return nil
	}

	// Skip Git-ignored directories.
	isIgnored, err := gitutils.IsPathIgnored(repoRoot, currentPath)
	if err != nil {
		return err
	}
	if isIgnored {
		return nil
	}

	entries, err := os.ReadDir(currentPath)
	if err != nil {
		return err
	}

	isEmpty := true
	for _, entry := range entries {
		name := entry.Name()
		if name == ".gitkeep" || strings.ToLower(name) == "thumbs.db" {
			continue
		}
		isEmpty = false
		break
	}

	gitkeepPath := filepath.Join(currentPath, ".gitkeep")
	if isEmpty {
		if _, err := os.Stat(gitkeepPath); os.IsNotExist(err) {
			if err := os.WriteFile(gitkeepPath, nil, 0o644); err != nil {
				return err
			}
			logx.Info(fmt.Sprintf("✨ Created .gitkeep in: %s", currentPath))
		}
	} else {
		if _, err := os.Stat(gitkeepPath); err == nil {
			if err := os.Remove(gitkeepPath); err != nil {
				return err
			}
			logx.Info(fmt.Sprintf("🧹 Removed .gitkeep from: %s", currentPath))
		}
	}

	for _, entry := range entries {
		if entry.IsDir() {
			if err := checkAndManageDirectory(filepath.Join(currentPath, entry.Name()), repoRoot); err != nil {
				return err
			}
		}
	}

	return nil
}
