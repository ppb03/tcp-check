package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"time"
)

const timeout = 5

type PortCheckRequest struct {
	IP   string `json:"ip"`
	Port int    `json:"port"`
}

type PortCheckResponse struct {
	IP     string `json:"ip"`
	Port   int    `json:"port"`
	Status string `json:"status"`
}

func checkPort(ctx context.Context, ip string, port int) (string, error) {
	address := fmt.Sprintf("%s:%d", ip, port)
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", address)
	if err != nil {
		return "closed", err
	}
	conn.Close()
	return "open", err
}

func checkPortHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req PortCheckRequest
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if req.IP == "" || req.Port == 0 {
		http.Error(w, "IP address and port are required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout * time.Second)
	defer cancel()

	status, err := checkPort(ctx, req.IP, req.Port)
	if err != nil && status != "closed" {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := PortCheckResponse{
		IP: req.IP,
		Port: req.Port,
		Status: status,
	}

	w.Header().Set("Content-Type", "applicatoin/json")
	json.NewEncoder(w).Encode(response)
}

func main() {
	http.HandleFunc("/tcp-check", checkPortHandler)
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatalf("Error starting server: %v\n", err)
	}
}