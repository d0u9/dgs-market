// Command dgs-market serves market quotes and instrument charts.
//
//	dgs-market -config FILE          serve
//	dgs-market -config FILE -check   check the configuration and exit
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/d0u9/dgs-market/internal/app"
)

func main() {
	path := flag.String("config", "", "path of the configuration file (required)")
	check := flag.Bool("check", false, "check the configuration and exit")
	flag.Parse()
	if err := run(*path, *check); err != nil {
		fmt.Fprintln(os.Stderr, "dgs-market:", err)
		os.Exit(1)
	}
}

func run(path string, check bool) error {
	if path == "" || flag.NArg() > 0 {
		return fmt.Errorf("usage: dgs-market -config FILE [-check]")
	}
	a, err := app.New(path, os.Getenv, os.Stderr)
	if err != nil || check {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return a.Run(ctx)
}
