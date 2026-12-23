package bootstrap

import (
	"context"
	"log"
	"net"
	"net/http"

	"github.com/TheSiberianPunk/goparse/internal/config"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/encoding/protojson"
)

// здесь все для запуска grpc и сваги
var GatewayJSON = runtime.WithMarshalerOption(runtime.MIMEWildcard, &runtime.JSONPb{
	MarshalOptions: protojson.MarshalOptions{UseProtoNames: true, EmitUnpopulated: true},
})

func AppRun(ctx context.Context, cfg config.Config, server *grpc.Server, gateway http.Handler, serviceName string) {
	defer server.Stop()
	go runGRPCServer(cfg.GRPCAddr, server)
	runGatewayServer(ctx, cfg.HTTPAddr, gateway, serviceName)
}

func runGRPCServer(addr string, server *grpc.Server) {
	lis, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	log.Print("grpc: ", addr)
	if err := server.Serve(lis); err != nil && err != grpc.ErrServerStopped {
		log.Fatal(err)
	}
}

func runGatewayServer(ctx context.Context, addr string, gateway http.Handler, serviceName string) {
	swaggerPath := "api/swagger/" + serviceName + "_api/" + serviceName + ".swagger.json"
	server := &http.Server{Addr: addr}
	server.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// свага живет на другом порту, иначе не сможем читать ответ из джс
		w.Header().Set("Access-Control-Allow-Origin", "*")
		// разрешенные методы и заголовки для браузера
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path == "/swagger.json" {
			http.ServeFile(w, r, swaggerPath)
			return
		}
		gateway.ServeHTTP(w, r)
	})
	go func() {
		<-ctx.Done()
		server.Close()
	}()

	log.Print("http: ", addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
