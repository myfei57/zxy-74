package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"steelpickle/internal/console"
	"steelpickle/internal/line"
)

func run(cfg Config) error {
	ln, err := line.New(cfg.DataDir)
	if err != nil {
		return err
	}
	if err := ln.Recover(); err != nil {
		return err
	}
	srv, err := console.NewServer(ln, cfg.WebDir)
	if err != nil {
		return err
	}
	httpSrv := &http.Server{Addr: cfg.Addr, Handler: srv.Routes()}
	errc := make(chan error, 1)
	go func() {
		errc <- httpSrv.ListenAndServe()
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-errc:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-stop:
	}
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()
	return httpSrv.Shutdown(ctx)
}
