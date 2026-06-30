package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/webnode/autodoc/internal/app"
	"github.com/webnode/autodoc/internal/config"
	"github.com/webnode/autodoc/internal/scheduler"
)

func main() {
	configPath := flag.String("config", "config.json", "config file path")
	count := flag.Int("count", 0, "number of articles for run (0 = default)")
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: autodoc <command> [flags]\n\nCommands:\n")
		fmt.Fprintf(os.Stderr, "  run       Generate articles now\n")
		fmt.Fprintf(os.Stderr, "  dry-run   Preview topics without LLM\n")
		fmt.Fprintf(os.Stderr, "  serve     Start daily scheduler daemon\n")
		fmt.Fprintf(os.Stderr, "  status    Show generation history\n\nFlags:\n")
		flag.PrintDefaults()
	}
	flag.Parse()

	args := flag.Args()
	if len(args) == 0 {
		flag.Usage()
		os.Exit(1)
	}

	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	runner := app.NewRunner(cfg)
	ctx := context.Background()

	switch args[0] {
	case "run":
		if err := runner.Run(ctx, *count); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "dry-run":
		if err := runner.DryRun(ctx); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "serve":
		sigCtx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
		defer stop()
		svc := scheduler.NewService(cfg.Schedule, runner)
		if err := svc.Start(sigCtx); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	case "status":
		if err := runner.Status(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		flag.Usage()
		os.Exit(1)
	}
}
