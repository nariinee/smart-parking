package main

import (
	"log"
	"net/http"
	"time"

	billinggrpc "smart-parking/services/billing/grpc"
	"smart-parking/services/billing/handler"
	"smart-parking/services/billing/repository"
	"smart-parking/services/billing/service"
	"smart-parking/shared/config"
)

func main() {
	// Подключаемся к PostgreSQL.
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	log.Println("Billing service connected to PostgreSQL")

	// Создаём репозиторий.
	billingRepository := repository.NewPostgresRepository(db)

	// Подключаемся к session-service по gRPC.
	sessionClient, err := billinggrpc.NewSessionClient("localhost:50051")
	if err != nil {
		log.Fatalf("Session service connection error: %v", err)
	}
	defer sessionClient.Close()

	log.Println("Connected to session-service via gRPC")

	// Создаём бизнес-логику.
	billingService := service.NewBillingService(
		billingRepository,
		sessionClient,
	)

	// Создаём HTTP-обработчик.
	billingHandler := handler.NewBillingHandler(billingService)

	mux := http.NewServeMux()

	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("billing-service is running"))
	})

	mux.HandleFunc("/api/v1/invoices", billingHandler.CreateInvoice)
	mux.HandleFunc("/api/v1/invoices/pay", billingHandler.PayInvoice)

	server := &http.Server{
		Addr:              ":8082",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("Billing service HTTP server started on port 8082")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("Billing service HTTP server error: %v", err)
	}
}
