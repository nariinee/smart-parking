package main

import (
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
	"os"
	"time"
)

func createProxy(target string) http.Handler {
	targetURL, err := url.Parse(target)
	if err != nil {
		log.Fatalf("Invalid target URL %s: %v", target, err)
	}

	proxy := httputil.NewSingleHostReverseProxy(targetURL)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		proxy.ServeHTTP(w, r)
	})
}

// buildHandler создаёт HTTP-маршруты Gateway.
func buildHandler(sessionTarget, billingTarget, docsDir string) http.Handler {
	mux := http.NewServeMux()

	// Раздаём файл OpenAPI.
	mux.Handle(
		"/swagger.yaml",
		http.FileServer(http.Dir(docsDir)),
	)

	// Раздаём файлы Swagger UI.
	mux.Handle(
		"/swagger/",
		http.StripPrefix(
			"/swagger/",
			http.FileServer(http.Dir(docsDir+"/swagger-ui")),
		),
	)

	// Проверка работоспособности Gateway.
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok","service":"api-gateway"}`))
	})

	// Запросы парковочных сессий.
	mux.Handle("/api/v1/sessions", createProxy(sessionTarget))

	// Запросы счетов.
	billingProxy := createProxy(billingTarget)
	mux.Handle("/api/v1/invoices", billingProxy)
	mux.Handle("/api/v1/invoices/", billingProxy)

	return mux
}

func main() {
	sessionTarget := os.Getenv("SESSION_SERVICE_URL")
	if sessionTarget == "" {
		sessionTarget = "http://localhost:8081"
	}

	billingTarget := os.Getenv("BILLING_SERVICE_URL")
	if billingTarget == "" {
		billingTarget = "http://localhost:8082"
	}

	docsDir := os.Getenv("DOCS_DIR")
	if docsDir == "" {
		docsDir = "./docs"
	}

	handler := buildHandler(sessionTarget, billingTarget, docsDir)

	server := &http.Server{
		Addr:              ":8080",
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Println("API Gateway is running on :8080")

	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("API Gateway failed: %v", err)
	}
}
