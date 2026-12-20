package main

import (
	"flag"
	"fmt"
	"path/filepath"
	"runtime/debug"

	"github.com/raulviigipuu/gitkeep/internal/gitkeep"
	"github.com/raulviigipuu/gitkeep/internal/gitutils"
	"github.com/raulviigipuu/gitkeep/internal/logx"
)

// Version can be overridden at build time via -ldflags.
var Version string

func buildVersion() string {
	if Version != "" {
		return Version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func main() {
	logx.Init(nil)

	versionFlag := flag.Bool("v", false, "Show version and exit")
	helpFlag := flag.Bool("h", false, "Show help and exit")
	flag.Parse()

	if *helpFlag {
		printHelp()
		return
	}

	if *versionFlag {
		fmt.Println("gitkeep", buildVersion())
		return
	}

	args := flag.Args()
	path := "."
	if len(args) > 0 {
		path = args[0]
	}

	if !gitutils.IsGitInstalled() {
		logx.Fatal("😕 Git is not installed. Please install Git and try again.")
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		logx.Fatal(fmt.Sprintf("🚫 Error resolving absolute path: %s", err))
	}

	isInGitRepo, _ := gitutils.CheckIfGitRepo(absPath)
	if !isInGitRepo {
		logx.Fatal(fmt.Sprintf("🔍 The path %s is not within a Git repository.", absPath))
	}

	logx.Info(fmt.Sprintf("🚀 Managing .gitkeep files in directory: %s", absPath))

	if err := gitkeep.ManageGitkeepFiles(absPath); err != nil {
		logx.Fatal(fmt.Sprintf("❌ Error managing .gitkeep files: %s", err))
	}

	logx.Info("✅ Operation completed successfully.")
}

func printHelp() {
	fmt.Println("gitkeep - Add and remove .gitkeep files in a directory (git repo)")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  gitkeep [options] [path]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -v       Show version and exit")
	fmt.Println("  -h       Show help and exit")
	fmt.Println()
	fmt.Println("Arguments:")
	fmt.Println("  path     Optional path to the directory (default: current directory)")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  gitkeep")
	fmt.Println("  gitkeep -v")
	fmt.Println("  gitkeep ./path/to/dir")
	fmt.Println()
}
