package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	mysqlMigrate "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	graphqlHandler "github.com/graphql-go/handler"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"clean-architecture/internal/infra/database"
	"clean-architecture/internal/infra/grpc/pb"
	grpcservice "clean-architecture/internal/infra/grpc/service"
	"clean-architecture/internal/infra/graph"
	"clean-architecture/internal/infra/web"
	"clean-architecture/internal/usecase"
)

func main() {
	db := connectWithRetry()
	defer db.Close()

	runMigrations(db)

	orderRepository := database.NewOrderRepository(db)
	createOrderUseCase := usecase.NewCreateOrderUseCase(orderRepository)
	listOrdersUseCase := usecase.NewListOrdersUseCase(orderRepository)

	go startWebServer(createOrderUseCase, listOrdersUseCase)
	go startGRPCServer(listOrdersUseCase)
	startGraphQLServer(listOrdersUseCase)
}

func connectWithRetry() *sql.DB {
	dsn := fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?parseTime=true",
		getEnv("DB_USER", "root"),
		getEnv("DB_PASSWORD", "root"),
		getEnv("DB_HOST", "localhost"),
		getEnv("DB_PORT", "3306"),
		getEnv("DB_NAME", "orders"),
	)

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("erro ao abrir conexão com o banco: %v", err)
	}

	const maxTentativas = 30
	for tentativa := 1; tentativa <= maxTentativas; tentativa++ {
		if err := db.Ping(); err == nil {
			log.Println("conectado ao banco de dados")
			return db
		}
		log.Printf("aguardando banco de dados ficar disponível (tentativa %d/%d)...", tentativa, maxTentativas)
		time.Sleep(2 * time.Second)
	}

	log.Fatalf("não foi possível conectar ao banco de dados após %d tentativas", maxTentativas)
	return nil
}

func runMigrations(db *sql.DB) {
	driver, err := mysqlMigrate.WithInstance(db, &mysqlMigrate.Config{})
	if err != nil {
		log.Fatalf("erro ao criar driver de migração: %v", err)
	}

	m, err := migrate.NewWithDatabaseInstance(
		"file://migrations",
		"mysql",
		driver,
	)
	if err != nil {
		log.Fatalf("erro ao inicializar migrações: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("erro ao aplicar migrações: %v", err)
	}

	log.Println("migrações aplicadas com sucesso")
}

func startWebServer(createOrderUseCase *usecase.CreateOrderUseCase, listOrdersUseCase *usecase.ListOrdersUseCase) {
	handler := web.NewOrderHandler(createOrderUseCase, listOrdersUseCase)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /order", handler.List)
	mux.HandleFunc("POST /order", handler.Create)

	port := getEnv("WEB_SERVER_PORT", "8000")
	log.Printf("servidor REST rodando na porta %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("erro ao iniciar servidor REST: %v", err)
	}
}

func startGRPCServer(listOrdersUseCase *usecase.ListOrdersUseCase) {
	port := getEnv("GRPC_SERVER_PORT", "50051")
	lis, err := net.Listen("tcp", ":"+port)
	if err != nil {
		log.Fatalf("erro ao abrir porta gRPC: %v", err)
	}

	grpcServer := grpc.NewServer()
	orderService := grpcservice.NewOrderService(listOrdersUseCase)
	pb.RegisterOrderServiceServer(grpcServer, orderService)
	reflection.Register(grpcServer)

	log.Printf("servidor gRPC rodando na porta %s", port)
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("erro ao iniciar servidor gRPC: %v", err)
	}
}

func startGraphQLServer(listOrdersUseCase *usecase.ListOrdersUseCase) {
	schema, err := graph.NewSchema(listOrdersUseCase)
	if err != nil {
		log.Fatalf("erro ao criar schema GraphQL: %v", err)
	}

	h := graphqlHandler.New(&graphqlHandler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	mux := http.NewServeMux()
	mux.Handle("/query", h)

	port := getEnv("GRAPHQL_SERVER_PORT", "8080")
	log.Printf("servidor GraphQL rodando na porta %s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("erro ao iniciar servidor GraphQL: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
