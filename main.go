package main

import (
	"fmt"
	"os"
	"runtime/debug"
	"strings"

	"github.com/toSuite/kage/internal/config"
	"github.com/toSuite/kage/internal/i18n"
	"github.com/toSuite/kage/internal/tui"

	tea "github.com/charmbracelet/bubbletea"
)

var Version = "dev"

func resolveVersion() string {
	v := strings.TrimSpace(Version)
	if v == "" || v == "dev" {
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" && bi.Main.Version != "(devel)" {
			v = bi.Main.Version
		}
	}
	if v == "" {
		return "dev"
	}
	if v != "dev" && !strings.HasPrefix(v, "v") {
		return "v" + v
	}
	return v
}

func main() {
	ver := resolveVersion()

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "-v", "--version", "version":
			fmt.Printf("kage %s (%s)\n", ver, tui.RepoURL)
			return
		}
	}

	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}
	i18n.Init(cfg.Language)

	forceLogin := false
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "login":
			forceLogin = true
		case "config":
			p, _ := config.ConfigPath()
			fmt.Println("Config file:", p)
			return
		case "-h", "--help", "help":
			fmt.Println(i18n.T("cli_desc"))
			fmt.Println()
			fmt.Println(i18n.T("cli_usage"))
			fmt.Println(i18n.T("cli_cmd_run"))
			fmt.Println(i18n.T("cli_cmd_login"))
			fmt.Println(i18n.T("cli_cmd_config"))
			fmt.Println(i18n.T("cli_cmd_version"))
			return
		}
	}

	p := tea.NewProgram(tui.NewModel(cfg, forceLogin, ver), tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
