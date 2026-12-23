package bootstrap

import (
	"context"
	"log"
	"net/http"

	converter_api "github.com/TheSiberianPunk/goparse/api/converter_api"
	"github.com/TheSiberianPunk/goparse/internal/config"
	"github.com/TheSiberianPunk/goparse/internal/converter"
	"github.com/TheSiberianPunk/goparse/internal/storage/converterstorage"
	"github.com/TheSiberianPunk/goparse/internal/storage/redisstorage"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// иниты постгри, редиски, сервиса, апи
func InitConverterStorage(ctx context.Context, cfg config.Config) *converterstorage.Storage {
	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatal(err)
	}
	return converterstorage.New(pool)
}

func InitConverterCache(cfg config.Config) *redisstorage.Cache {
	c := redis.NewClient(&redis.Options{Addr: cfg.RedisAddr})
	return redisstorage.New(c)
}

func InitConverterConsumer(cfg config.Config) *kafka.Reader {
	return kafka.NewReader(kafka.ReaderConfig{
		Brokers: []string{cfg.KafkaBrokers},
		Topic:   "parse.tasks",
		GroupID: "converter",
	})
}

func InitConverterService(storage *converterstorage.Storage, cache *redisstorage.Cache) *converter.Service {
	return converter.New(storage, cache)
}

func InitConverterAPI(ctx context.Context, cfg config.Config, svc *converter.Service) (*grpc.Server, http.Handler) {
	server := grpc.NewServer()
	converter_api.RegisterConverterServiceServer(server, converter.NewHandler(svc))

	mux := runtime.NewServeMux(GatewayJSON) // см сервер
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := converter_api.RegisterConverterServiceHandlerFromEndpoint(ctx, mux, cfg.GRPCAddr, opts); err != nil {
		log.Fatal(err)
	}
	return server, mux
}
