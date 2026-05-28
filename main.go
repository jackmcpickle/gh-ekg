package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/preflight"
	"github.com/jackmcpickle/gh-ekg/internal/store"
	"github.com/jackmcpickle/gh-ekg/internal/tui"
)

var version = "dev"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("gh-ekg " + version)
		os.Exit(0)
	}
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	repoFlag := flag.String("repo", "", "owner/repo (default: detect from git remote)")
	flag.Parse()

	runner := preflight.ExecRunner{}
	if err := preflight.CheckGHInstalled(runner); err != nil {
		return err
	}
	if err := preflight.CheckGHAuth(runner); err != nil {
		return err
	}

	owner, repo, err := preflight.DetectRepo(*repoFlag)
	if err != nil {
		return fmt.Errorf("cannot detect repo: %w\n\nUse: gh ekg --repo owner/name", err)
	}

	dataDir, err := preflight.ResolveDataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}

	st, err := store.New(preflight.DBPath(dataDir, owner, repo))
	if err != nil {
		return err
	}
	defer st.Close()

	client, err := github.NewGHClient()
	if err != nil {
		return err
	}

	repoID, err := st.UpsertRepo(owner, repo)
	if err != nil {
		return err
	}

	refreshCh := make(chan struct{}, 1)
	resultCh := make(chan poller.PollResult, 1)
	boostCh := make(chan int64, 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := poller.New(client, st, owner, repo, repoID, boostCh)
	go p.Run(ctx, refreshCh, resultCh)

	// Initial fetch so TUI has data on first render
	refreshCh <- struct{}{}
	<-resultCh

	app := tui.NewApp(st, client, owner, repo, repoID, refreshCh, resultCh, boostCh)
	_, err = tea.NewProgram(app).Run()
	return err
}
