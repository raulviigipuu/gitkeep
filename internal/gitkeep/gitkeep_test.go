package gitkeep

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/raulviigipuu/gitkeep/internal/logx"
)

func initTempGitRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	cmd := exec.Command("git", "init", "-q")
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init failed: %v (%s)", err, string(out))
	}
	return dir
}

func TestManageGitkeepFilesAddsRemovesAndSkipsIgnored(t *testing.T) {
	logx.Init(nil)
	repo := initTempGitRepo(t)

	// Configure .gitignore to ignore ignored_dir/
	if err := os.WriteFile(filepath.Join(repo, ".gitignore"), []byte("ignored_dir/\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	emptyDir := filepath.Join(repo, "empty_dir")
	nonEmptyDir := filepath.Join(repo, "non_empty_dir")
	ignoredDir := filepath.Join(repo, "ignored_dir")

	for _, d := range []string{emptyDir, nonEmptyDir, ignoredDir} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// Put a real file + stale .gitkeep in nonEmptyDir
	if err := os.WriteFile(filepath.Join(nonEmptyDir, "hello.txt"), []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(nonEmptyDir, ".gitkeep"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	if err := ManageGitkeepFiles(repo); err != nil {
		t.Fatalf("ManageGitkeepFiles failed: %v", err)
	}

	// empty_dir should now have .gitkeep
	if _, err := os.Stat(filepath.Join(emptyDir, ".gitkeep")); err != nil {
		t.Fatalf("expected .gitkeep in empty_dir, got err: %v", err)
	}

	// non_empty_dir should have had its stale .gitkeep removed
	if _, err := os.Stat(filepath.Join(nonEmptyDir, ".gitkeep")); !os.IsNotExist(err) {
		t.Fatalf("expected stale .gitkeep to be removed from non_empty_dir")
	}

	// ignored_dir should NOT receive a .gitkeep
	if _, err := os.Stat(filepath.Join(ignoredDir, ".gitkeep")); !os.IsNotExist(err) {
		t.Fatalf("expected ignored_dir to be skipped")
	}
}

func TestManageGitkeepFilesRejectsNonGitDir(t *testing.T) {
	logx.Init(nil)
	dir := t.TempDir()
	if err := ManageGitkeepFiles(dir); err == nil {
		t.Fatal("expected error when target is outside a Git repository")
	}
}
