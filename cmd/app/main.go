package main

import (
	"cmp"
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sync/atomic"
	"syscall"

	"github.com/chickeniq/headscale-aio/internal/backend"
	"github.com/chickeniq/headscale-aio/internal/web"
	"github.com/glebarez/sqlite"
	"github.com/juanfont/headscale/hscontrol/db/sqliteconfig"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

func main() {
	cfgPath := flag.String("config", os.Getenv("AIO_CONFIG"), "config file")
	addr := flag.String("addr", cmp.Or(os.Getenv("AIO_ADDR"), "127.0.0.1:8080"), "listen address")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *cfgPath, *addr); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, cfgPath, addr string) error {
	if cfgPath == "" {
		return errors.New("a config file is required: set -config or AIO_CONFIG")
	}

	if ext := filepath.Ext(cfgPath); ext != ".hujson" && ext != ".json" {
		return errors.New("the config must be a .hujson or .json file")
	}

	if _, err := os.Stat(cfgPath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(cfgPath, []byte("{}\n"), 0o600); err != nil {
			return err
		}
	}

	dsn, err := sqliteconfig.Default(filepath.Join(filepath.Dir(cfgPath), "aio.db")).ToURL()
	if err != nil {
		return err
	}

	db, err := gorm.Open(sqlite.Open(dsn))
	if err != nil {
		return err
	}

	var ui atomic.Pointer[http.ServeMux]
	ui.Store(http.NewServeMux())
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return web.Serve(ctx, addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ui.Load().ServeHTTP(w, r)
		}))
	})

	g.Go(func() error {
		for ctx.Err() == nil {
			err := serve(ctx, cfgPath, db, &ui)
			if err == nil || ctx.Err() != nil {
				continue
			}

			if err := recovery(ctx, cfgPath, db, err, &ui); err != nil {
				return err
			}
		}

		return nil
	})

	return g.Wait()
}

func serve(ctx context.Context, cfgPath string, db *gorm.DB, ui *atomic.Pointer[http.ServeMux]) error {
	ctx, restart := context.WithCancel(ctx)
	defer restart()

	hc, err := backend.New(ctx, cfgPath, db)
	if err != nil {
		return err
	}

	mux, err := web.New(ctx, hc, db, restart)
	if err != nil {
		return err
	}

	ui.Store(mux)
	return hc.Serve(ctx)
}

func recovery(ctx context.Context, cfgPath string, db *gorm.DB, failure error, ui *atomic.Pointer[http.ServeMux]) error {
	ctx, restart := context.WithCancel(ctx)
	defer restart()

	mux, err := web.Recovery(ctx, cfgPath, db, restart, failure)
	if err != nil {
		return err
	}

	log.Printf("recovery mode: %v", failure)
	ui.Store(mux)
	<-ctx.Done()
	return nil
}
