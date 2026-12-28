package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/ranupratapsingh/snowflake_id_k8s/snowflake"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	http.HandleFunc("/generate", generateHandler)
	http.HandleFunc("/generate_base36", generateBase36Handler)
	server := &http.Server{
		Addr:              ":8080",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	slog.Info("starting server", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil {
		slog.Error("server stopped", "error", err)
		os.Exit(1)
	}
}

func generateHandler(w http.ResponseWriter, r *http.Request) {
	id := snowflake.GenerateInt64()
	w.Header().Set("Content-Type", "application/json")
	res := map[string]int64{"id": id}
	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}

func generateBase36Handler(w http.ResponseWriter, r *http.Request) {
	s36 := snowflake.GenerateBase36()
	w.Header().Set("Content-Type", "application/json")
	res := map[string]string{"id": s36}
	if err := json.NewEncoder(w).Encode(res); err != nil {
		slog.Error("failed to write response", "error", err)
	}
}
