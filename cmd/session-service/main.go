package main

import (
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"smart-parking/config"
	sessiongrpc "smart-parking/internal/session/grpc"
	"smart-parking/internal/session/handler"
	"smart-parking/internal/session/repository"
	"smart-parking/internal/session/service"
	"smart-parking/pkg/kafka"
	proto "smart-parking/shared/proto"

	"google.golang.org/grpc"
)

func main() {
	// РџРѕРґРєР»СЋС‡Р°РµРјСЃСЏ Рє PostgreSQL.
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	log.Println("Connected to PostgreSQL")

	// РџРѕРґРєР»СЋС‡Р°РµРјСЃСЏ Рє Redis.
	redisClient, err := config.ConnectRedis()
	if err != nil {
		log.Fatalf("Redis connection error: %v", err)
	}
	defer redisClient.Close()

	log.Println("Session service connected to Redis")

	redisRepository := repository.NewRedisRepository(redisClient)
	sessionRepository := repository.NewPostgresRepository(db)

	kafkaAddress := os.Getenv("KAFKA_BROKER")
	if kafkaAddress == "" {
		kafkaAddress = "localhost:9092"
	}

	kafkaProducer := kafka.NewProducer(
		kafkaAddress,
		"parking-events",
	)
	defer kafkaProducer.Close()

	log.Println("Session service connected to Kafka")

	// РЎРѕР·РґР°С‘Рј Р±РёР·РЅРµСЃ-Р»РѕРіРёРєСѓ.
	sessionService := service.NewSessionService(
		sessionRepository,
		redisRepository,
		kafkaProducer,
	)

	sessionHandler := handler.NewSessionHandler(sessionService)

	// РЎРѕР·РґР°С‘Рј HTTP-СЃРµСЂРІРµСЂ.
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

	// РЎРѕР·РґР°С‘Рј gRPC-СЃРµСЂРІРµСЂ.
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
