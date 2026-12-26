package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/common"
	"github.com/chickeniq/headscale-aio/internal/web"
	"golang.org/x/sync/errgroup"
)

func main() {
	dataDir := flag.String("data", os.Getenv("AIO_DATA"), "data directory")
	addr := flag.String("addr", cmp.Or(os.Getenv("AIO_ADDR"), "127.0.0.1:8080"), "listen address")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *dataDir, *addr); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, dataDir, addr string) error {
	if dataDir == "" {
		return errors.New("a data directory is required: set -data or AIO_DATA")
	}

	a, err := auth.New(dataDir)
	if err != nil {
		return err
	}

	b, err := backend.New(dataDir, a)
	if err != nil {
		return err
	}

	runCtx, stop := signal.NotifyContext(ctx, common.RestartSignal)
	defer stop()

	if err := serve(runCtx, addr, b, a); err != nil && runCtx.Err() == nil {
		if err := web.RunRecovery(runCtx, addr, b, a, err); err != nil {
			return err
		}
	}

	if ctx.Err() != nil {
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}

	return syscall.Exec(exe, os.Args, os.Environ())
}

func serve(ctx context.Context, addr string, b *backend.Backend, a *auth.Store) error {
	if err := b.Start(ctx); err != nil {
		return err
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return b.Serve(ctx) })
	g.Go(func() error {
		if !a.HasAdmin() {
			return web.RunSetup(ctx, addr, b, a)
		}

		return web.Run(ctx, addr, b, a)
	})

	return g.Wait()
}
