package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"smart-parking/config"
	billinggrpc "smart-parking/internal/billing/grpc"
	"smart-parking/internal/billing/handler"
	"smart-parking/internal/billing/repository"
	"smart-parking/internal/billing/service"
)

func main() {
	// РџРѕРґРєР»СЋС‡Р°РµРјСЃСЏ Рє PostgreSQL.
	db, err := config.ConnectDB()
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer db.Close()

	log.Println("Billing service connected to PostgreSQL")

	// РЎРѕР·РґР°С‘Рј СЂРµРїРѕР·РёС‚РѕСЂРёР№.
	billingRepository := repository.NewPostgresRepository(db)

	// РџРѕРґРєР»СЋС‡Р°РµРјСЃСЏ Рє session-service РїРѕ gRPC.
	sessionGRPCAddress := os.Getenv("SESSION_GRPC_ADDRESS")
	if sessionGRPCAddress == "" {
		sessionGRPCAddress = "localhost:50051"
	}

	sessionClient, err := billinggrpc.NewSessionClient(sessionGRPCAddress)
	if err != nil {
		log.Fatalf("Session service connection error: %v", err)
	}
	defer sessionClient.Close()

	log.Println("Connected to session-service via gRPC")

	// РЎРѕР·РґР°С‘Рј Р±РёР·РЅРµСЃ-Р»РѕРіРёРєСѓ.
	billingService := service.NewBillingService(
		billingRepository,
		sessionClient,
	)

	// РЎРѕР·РґР°С‘Рј HTTP-РѕР±СЂР°Р±РѕС‚С‡РёРє.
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
