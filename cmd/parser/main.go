package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/TheSiberianPunk/goparse/internal/bootstrap"
	"github.com/TheSiberianPunk/goparse/internal/config"
)

func main() {
	//см main.go для конвертера
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.Load("parser")
	if err != nil {
		log.Fatal(err)
	}

	storage := bootstrap.InitParserStorage(ctx, cfg)
	defer storage.Close()
	prod := bootstrap.InitParserProducer(cfg)
	defer prod.Close()
	svc := bootstrap.InitParserService(storage, prod)
	server, gateway := bootstrap.InitParserAPI(ctx, cfg, svc)
	bootstrap.AppRun(ctx, cfg, server, gateway, "parser")
}
