package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	"github.com/Avikshit28/DevRoom/internal/config"
	"github.com/Avikshit28/DevRoom/internal/server"
)
func main(){
	if err := run(); err != nil{
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}

}
func run()error{
	//6c-6h
	 
	cfg, err := config.Load()
	if err!= nil{
		return err
	}
	var handler slog.Handler = slog.NewTextHandler(os.Stdout, nil)
	if cfg.Env == "prod"{
		handler = slog.NewJSONHandler(os.Stdout, nil)
	}
	logger := slog.New(handler)
	srv := &http.Server{
		Addr:		cfg.Addr,
		Handler:	server.New(logger).Routes(),
		ReadHeaderTimeout:	5 * time.Second,
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errCh := make(chan error, 1)
	go func(){
		logger.Info("server starting", "addr", cfg.Addr, "env", cfg.Env)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed){
			errCh <- err
		}
		close(errCh)
	}()
	select{
	case err := <-errCh:
		return err
	case <- ctx.Done():
	}
	logger.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)

}