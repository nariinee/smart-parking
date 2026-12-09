package main

import (
	"log"
	"net"
	"net/http"
	"time"

	sessiongrpc "smart-parking/services/session/grpc"
	"smart-parking/services/session/handler"
	"smart-parking/services/session/repository"
	"smart-parking/services/session/service"
	"smart-parking/shared/config"
	"smart-parking/shared/kafka"
	proto "smart-parking/shared/proto"

	"google.golang.org/grpc"
)

func main() {
	// Подключаемся к PostgreSQL.
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	log.Println("Connected to PostgreSQL")

	// Подключаемся к Redis.
	redisClient, err := config.ConnectRedis()
	if err != nil {
		log.Fatalf("Redis connection error: %v", err)
	}
	defer redisClient.Close()

	log.Println("Session service connected to Redis")

	redisRepository := repository.NewRedisRepository(redisClient)
	sessionRepository := repository.NewPostgresRepository(db)

	// Подключаемся к Kafka.
	kafkaProducer := kafka.NewProducer(
		"localhost:9092",
		"parking-events",
	)
	defer kafkaProducer.Close()

	log.Println("Session service connected to Kafka")

	// Создаём бизнес-логику.
	sessionService := service.NewSessionService(
		sessionRepository,
		redisRepository,
		kafkaProducer,
	)

	sessionHandler := handler.NewSessionHandler(sessionService)

	// Создаём HTTP-сервер.
	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("session-service is running"))
	})

	mux.HandleFunc("/api/v1/sessions", sessionHandler.CreateSession)

	httpServer := &http.Server{
		Addr:              ":8081",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	// Создаём gRPC-сервер.
	listener, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("Failed to listen for gRPC: %v", err)
	}

	grpcServer := grpc.NewServer()

	proto.RegisterSessionServiceServer(
		grpcServer,
		sessiongrpc.NewSessionGRPCServer(sessionService),
	)

	go func() {
		log.Println("gRPC server started on port 50051")

		if err := grpcServer.Serve(listener); err != nil {
			log.Fatalf("gRPC server error: %v", err)
		}
	}()

	log.Println("HTTP server started on port 8081")

	if err := httpServer.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatalf("HTTP server error: %v", err)
	}
}
