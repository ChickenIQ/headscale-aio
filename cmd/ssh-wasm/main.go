//go:build js && wasm

package main

import (
	"context"
	"errors"
	"io"
	"net"
	"syscall/js"
	"time"

	"golang.org/x/crypto/ssh"
	"tailscale.com/cmd/tsconnect/termwriter"
	"tailscale.com/ipn/store/mem"
	"tailscale.com/tsnet"
	"tailscale.com/types/logger"
)

var node *tsnet.Server

type session struct {
	ssh   *ssh.Session
	stdin io.Writer
}

func main() {
	js.Global().Set("startNode", js.FuncOf(func(this js.Value, args []js.Value) any {
		node = &tsnet.Server{
			ControlURL: js.Global().Get("location").Get("origin").String(),
			AuthKey:    args[0].String(),
			UserLogf:   logger.Discard,
			Store:      new(mem.Store),
			Hostname:   "aio-ssh",
			Dir:        "/tsnet",
			Ephemeral:  true,
		}

		return js.Global().Get("Promise").New(js.FuncOf(func(this js.Value, p []js.Value) any {
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
				defer cancel()
				if _, err := node.Up(ctx); err != nil {
					p[1].Invoke(err.Error())
					return
				}
				p[0].Invoke()
			}()
			return nil
		}))
	}))

	js.Global().Set("startSSH", js.FuncOf(func(this js.Value, args []js.Value) any {
		s := &session{}
		go func() {
			msg := ""
			if err := s.run(args[0]); err != nil {
				msg = err.Error()
			}
			args[0].Call("done", msg)
		}()

		return map[string]any{
			"input": js.FuncOf(func(this js.Value, args []js.Value) any {
				if s.stdin != nil {
					s.stdin.Write([]byte(args[0].String()))
				}
				return nil
			}),

			"resize": js.FuncOf(func(this js.Value, args []js.Value) any {
				if s.ssh != nil {
					s.ssh.WindowChange(args[0].Int(), args[1].Int())
				}
				return nil
			}),
		}
	}))

	select {}
}

func (s *session) run(cfg js.Value) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	host := net.JoinHostPort(cfg.Get("host").String(), "22")

	c, err := node.Dial(ctx, "tcp", host)
	if err != nil {
		return err
	}
	defer c.Close()

	conn, chans, reqs, err := ssh.NewClientConn(c, host, &ssh.ClientConfig{
		User: cfg.Get("user").String(),
		// The tailnet already authenticates the peer.
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		BannerCallback: func(msg string) error {
			cfg.Call("banner", msg)
			return nil
		},
	})
	if err != nil {
		return err
	}

	client := ssh.NewClient(conn, chans, reqs)
	defer client.Close()

	sess, err := client.NewSession()
	if err != nil {
		return err
	}

	stdin, err := sess.StdinPipe()
	if err != nil {
		return err
	}

	write := func(data string) { cfg.Call("write", data) }
	sess.Stdout = termwriter.New(write)
	sess.Stderr = termwriter.New(write)

	if err := sess.RequestPty("xterm-256color", cfg.Get("rows").Int(), cfg.Get("cols").Int(), nil); err != nil {
		return err
	}

	if err := sess.Shell(); err != nil {
		return err
	}

	s.ssh, s.stdin = sess, stdin
	err = sess.Wait()

	if _, ok := errors.AsType[*ssh.ExitError](err); ok {
		return nil
	}

	return err
}
