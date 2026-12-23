package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/TheSiberianPunk/goparse/internal/bootstrap"
	"github.com/TheSiberianPunk/goparse/internal/config"
	"github.com/TheSiberianPunk/goparse/internal/consumer"
)

func main() {
	//запуск контекста, подписываемся на отмены (сигкилы, докеровские сигналы и все такое), деферим чтобы не текла память
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()

	cfg, err := config.Load("converter")
	if err != nil {
		log.Fatal(err)
	}

	//бутстрапим все остальное - кэш, бд, микросервис, итд итп
	storage := bootstrap.InitConverterStorage(ctx, cfg)
	defer storage.Close()
	cache := bootstrap.InitConverterCache(cfg)
	defer cache.Close()
	svc := bootstrap.InitConverterService(storage, cache)
	reader := bootstrap.InitConverterConsumer(cfg)
	defer reader.Close()
	go consumer.Consume(ctx, reader, svc)
	server, gateway := bootstrap.InitConverterAPI(ctx, cfg, svc)
	bootstrap.AppRun(ctx, cfg, server, gateway, "converter")
}
