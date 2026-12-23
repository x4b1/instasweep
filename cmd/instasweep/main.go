// Command instasweep runs a local backoffice to clean up an Instagram account.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/lmittmann/tint"

	"github.com/x4b1/instasweep/internal/selection"
	"github.com/x4b1/instasweep/internal/server"
	"github.com/x4b1/instasweep/web"
)

type config struct {
	sessionFile        string
	defaultSessionFile string
	port               string
}

func main() {
	slog.SetDefault(slog.New(tint.NewHandler(os.Stderr, nil)))

	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	cfg, err := parseFlags()
	if err != nil {
		return err
	}

	assets, err := fs.Sub(web.Dist, "dist")
	if err != nil {
		return err
	}
	if _, err := fs.Stat(assets, "index.html"); err != nil {
		return errors.New("frontend not built: run `npm ci && npm run build` in web/, then start again")
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	selectionFile, err := migrate(cfg)
	if err != nil {
		return err
	}

	client, err := login(ctx, cfg.sessionFile)
	if err != nil {
		return err
	}

	services, jobs := wire(client, selection.NewStore(selectionFile))
	defer jobs.Close()

	return server.Run(ctx, cfg.port, server.NewHandler(assets, services))
}

// migrate moves the files saved under earlier names, so that neither the session
// nor the ticks are lost, and returns where the ticks are kept.
func migrate(cfg config) (string, error) {
	selectionFile := cfg.sessionFile + "-selection.json"
	// From when only chats could be ticked.
	old := []string{cfg.sessionFile + "-chats.json"}

	if cfg.sessionFile == cfg.defaultSessionFile {
		// From when the project was called instagram-diff.
		before := filepath.Join(filepath.Dir(cfg.sessionFile), ".instadiff")
		if err := adopt(cfg.sessionFile, before); err != nil {
			return "", err
		}
		old = append(old, before+"-selection.json", before+"-chats.json")
	}

	return selectionFile, adopt(selectionFile, old...)
}

// adopt renames the first of the old files that exists to path, unless path already does.
func adopt(path string, old ...string) error {
	switch _, err := os.Stat(path); {
	case err == nil:
		return nil
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	for _, o := range old {
		err := os.Rename(o, path)
		if err == nil {
			return nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("moving %s: %w", o, err)
		}
	}

	return nil
}

func parseFlags() (config, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return config{}, fmt.Errorf("finding home directory: %w", err)
	}

	var cfg config
	cfg.defaultSessionFile = filepath.Join(home, ".instasweep")
	flag.StringVar(&cfg.sessionFile, "sessionFile", cfg.defaultSessionFile, "Session file")
	flag.StringVar(&cfg.port, "port", "3000", "Port to expose result")
	flag.Parse()

	return cfg, nil
}
