package main

import (
	"cmp"
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/chickeniq/headscale-aio/internal/auth"
	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/store"
	"github.com/chickeniq/headscale-aio/internal/web"
	"golang.org/x/sync/errgroup"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	dataDir, addr := os.Getenv("AIO_DATA"), cmp.Or(os.Getenv("AIO_ADDR"), "127.0.0.1:8080")
	if dataDir == "" {
		return errors.New("a data directory is required: set AIO_DATA")
	}

	st, err := store.New(dataDir)
	if err != nil {
		return err
	}

	a, err := auth.New(st)
	if err != nil {
		return err
	}

	runCtx, stop := signal.NotifyContext(ctx, web.RestartSignal)
	defer stop()

	if failure := serve(runCtx, addr, st, a); failure != nil && runCtx.Err() == nil {
		if err := web.RunRecovery(runCtx, addr, st, a, failure); err != nil {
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

func serve(ctx context.Context, addr string, st *store.Store, a *auth.Auth) error {
	b, err := backend.New(ctx, st, a)
	if err != nil {
		return err
	}

	g, ctx := errgroup.WithContext(ctx)
	g.Go(func() error { return b.Serve(ctx) })
	g.Go(func() error {
		if !a.HasAdmin() || os.Getenv("AIO_FORCE_SETUP") == "true" {
			return web.RunSetup(ctx, addr, b)
		}

		return web.Run(ctx, addr, b)
	})

	return g.Wait()
}
