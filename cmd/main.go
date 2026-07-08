package main

import (
	"log"
	"net/http"
	"os"
	"strings"

	"gateway-ppob-go/database"
	"gateway-ppob-go/handler"
)

func env(key, fallback string) string {
	v := strings.TrimSpace(os.Getenv(key))
	if v == "" {
		return fallback
	}
	return v
}

func main() {
	database.Connect()

	mux := http.NewServeMux()
	mux.HandleFunc("/ppob", handler.PPOBHandler)

	mux.HandleFunc("/trx_gateway_log", handler.TrxGatewayLogHandler)

	port := env("APP_PORT", "8094")

	log.Printf("Gateway PPOB service running on :%s", port)
	log.Fatal(http.ListenAndServe(":"+port, mux))
}