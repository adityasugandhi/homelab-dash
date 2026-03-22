package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

//go:embed dashboard.html
var dashboardHTML embed.FS

func main() {
	http.HandleFunc("/", handleHome)
	http.HandleFunc("/api/ping", handlePing)
	http.HandleFunc("/api/system", handleSystem)
	http.HandleFunc("/api/containers", handleContainers)
	fmt.Println("homelab-dash listening on :9090")
	http.ListenAndServe(":9090", nil)
}

func handleHome(w http.ResponseWriter, r *http.Request) {
	data, err := dashboardHTML.ReadFile("dashboard.html")
	if err != nil {
		http.Error(w, "Failed to load dashboard", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html")
	w.Write(data)
}

func handleSystem(w http.ResponseWriter, r *http.Request) {

	metrics, err := collectMetrics()
	if err != nil {
		http.Error(w, "Failed to collect system metrics", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(metrics)
}
func handlePing(w http.ResponseWriter, r *http.Request) {
	type PingResponse struct {
		Status    string `json:"status"`
		Timestamp string `json:"timestamp"`
		Info      string `json:"info,omitempty"`
	}

	w.Header().Set("Content-Type", "application/json")
	resp := PingResponse{Status: "ok", Timestamp: time.Now().Format(time.RFC3339), Info: "pong"}
	json.NewEncoder(w).Encode(resp)
}
