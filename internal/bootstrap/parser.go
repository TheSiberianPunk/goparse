package bootstrap

import (
	"context"
	"log"
	"net/http"

	parser_api "github.com/TheSiberianPunk/goparse/api/parser_api"
	"github.com/TheSiberianPunk/goparse/internal/config"
	"github.com/TheSiberianPunk/goparse/internal/parser"
	"github.com/TheSiberianPunk/goparse/internal/producer"
	"github.com/TheSiberianPunk/goparse/internal/storage/parserstorage"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/segmentio/kafka-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// суть та же что у конвертера
func InitParserStorage(ctx context.Context, cfg config.Config) *parserstorage.Storage {
	pool, err := pgxpool.New(ctx, cfg.PostgresDSN)
	if err != nil {
		log.Fatal(err)
	}
	return parserstorage.New(pool)
}

func InitParserProducer(cfg config.Config) *producer.Producer {
	w := &kafka.Writer{Addr: kafka.TCP(cfg.KafkaBrokers), Topic: "parse.tasks", Balancer: &kafka.LeastBytes{}}
	return producer.New(w)
}

func InitParserService(storage *parserstorage.Storage, prod *producer.Producer) *parser.Service {
	return parser.New(storage, prod)
}

func InitParserAPI(ctx context.Context, cfg config.Config, svc *parser.Service) (*grpc.Server, http.Handler) {
	server := grpc.NewServer()
	parser_api.RegisterParserServiceServer(server, parser.NewHandler(svc))

	mux := runtime.NewServeMux(GatewayJSON)
	opts := []grpc.DialOption{grpc.WithTransportCredentials(insecure.NewCredentials())}
	if err := parser_api.RegisterParserServiceHandlerFromEndpoint(ctx, mux, cfg.GRPCAddr, opts); err != nil {
		log.Fatal(err)
	}
	return server, mux
}
