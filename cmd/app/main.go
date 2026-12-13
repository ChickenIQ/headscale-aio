package main

import (
	"bytes"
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

	"github.com/chickeniq/headscale-aio/internal/accounts"
	"github.com/chickeniq/headscale-aio/internal/hs"
	"github.com/chickeniq/headscale-aio/internal/web"
	"github.com/glebarez/sqlite"
	"golang.org/x/sync/errgroup"
	"gorm.io/gorm"
)

func main() {
	cfgPath := flag.String("config", os.Getenv("HS_CONFIG"), "config file")
	addr := flag.String("addr", cmp.Or(os.Getenv("HS_ADDR"), "127.0.0.1:8080"), "listen address")
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, *cfgPath, *addr); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context, cfgPath, addr string) error {
	if cfgPath == "" {
		return errors.New("a config file is required: set -config or HS_CONFIG")
	}

	if _, err := os.Stat(cfgPath); errors.Is(err, os.ErrNotExist) {
		if err := os.WriteFile(cfgPath, []byte("{}\n"), 0o600); err != nil {
			return err
		}
	}

	db, err := gorm.Open(sqlite.Open(filepath.Join(filepath.Dir(cfgPath), "aio.db") + "?_pragma=busy_timeout(5000)&_txlock=immediate"))
	if err != nil {
		return err
	}

	var mux atomic.Pointer[http.ServeMux]
	g, ctx := errgroup.WithContext(ctx)

	g.Go(func() error {
		return web.Serve(ctx, addr, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			mux := mux.Load()
			if mux == nil {
				http.Error(w, "starting", http.StatusServiceUnavailable)
				return
			}

			mux.ServeHTTP(w, r)
		}))
	})

	g.Go(func() error {
		var good []byte
		for ctx.Err() == nil {
			cfg, err := os.ReadFile(cfgPath)
			if err != nil {
				return err
			}

			err = serve(ctx, cfgPath, db, &mux)
			if err == nil {
				good = cfg
				continue
			}

			if good == nil || bytes.Equal(cfg, good) {
				return err
			}

			log.Printf("restoring the previous config: %v", err)
			if err := os.WriteFile(cfgPath, good, 0o600); err != nil {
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

	hc, err := hs.New(ctx, cfgPath)
	if err != nil {
		return err
	}

	ac, err := accounts.New(db, hc)
	if err != nil {
		return err
	}

	mux, err := web.New(ctx, hc, ac, db, restart)
	if err != nil {
		return err
	}

	ui.Store(mux)
	return hc.Serve(ctx)
}
