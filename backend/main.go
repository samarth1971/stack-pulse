package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	_ "github.com/lib/pq"
)

type StatPayload struct {
	ServerName string `json:"server_name"`
	CpuUsage   int    `json:"cpu_usage"`
	RamUsage   int    `json:"ram_usage"`
	Status     string `json:"status"`
}

type ClientChan chan string

var (
	db           *sql.DB
	clients      = make(map[ClientChan]bool)
	clientsMutex sync.Mutex
)

func main() {
	var err error
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:supersecretpassword@localhost:5432/stackpulse?sslmode=disable"
	}

	// Connect to Database
	for i := 0; i < 5; i++ {
		db, err = sql.Open("postgres", dbURL)
		if err == nil {
			err = db.Ping()
			if err == nil {
				break
			}
		}
		log.Println("Waiting for database connection...")
		time.Sleep(2 * time.Second)
	}
	if err != nil {
		log.Fatalf("Could not connect to DB: %v", err)
	}

	// Create Ephemeral Schema Table
	_, err = db.Exec(`CREATE TABLE IF NOT EXISTS metrics (
		id SERIAL PRIMARY KEY,
		server_name TEXT NOT NULL,
		cpu_usage INT NOT NULL,
		ram_usage INT NOT NULL,
		status TEXT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);`)
	if err != nil {
		log.Fatalf("Failed to create table: %v", err)
	}

	// Background worker: Expire metrics data older than 5 minutes
	go func() {
		for {
			time.Sleep(10 * time.Second)
			_, err := db.Exec("DELETE FROM metrics WHERE created_at < NOW() - INTERVAL '5 minutes';")
			if err != nil {
				log.Println("Error cleaning metrics:", err)
			}
		}
	}()

	// API Routes
	http.HandleFunc("/api/ping", handlePing)
	http.HandleFunc("/api/stream", handleStream)

	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func handlePing(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var p StatPayload
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	_, err := db.Exec("INSERT INTO metrics (server_name, cpu_usage, ram_usage, status) VALUES ($1, $2, $3, $4)",
		p.ServerName, p.CpuUsage, p.RamUsage, p.Status)
	if err != nil {
		http.Error(w, "Database error", http.StatusInternalServerError)
		return
	}

	// Broadcast data to all listening UI SSE connections
	jsonBytes, _ := json.Marshal(p)
	clientsMutex.Lock()
	for msgChan := range clients {
		msgChan <- string(jsonBytes)
	}
	clientsMutex.Unlock()

	w.WriteHeader(http.StatusAccepted)
	w.Write([]byte(`{"message": "Metrics logged and broadcasted"}`))
}

func handleStream(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("Access-Control-Allow-Origin", "*")

	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming unsupported", http.StatusInternalServerError)
		return
	}

	messageChan := make(ClientChan)
	clientsMutex.Lock()
	clients[messageChan] = true
	clientsMutex.Unlock()

	defer func() {
		clientsMutex.Lock()
		delete(clients, messageChan)
		clientsMutex.Unlock()
		close(messageChan)
	}()

	notify := r.Context().Done()
	for {
		select {
		case <-notify:
			return
		case msg := <-messageChan:
			fmt.Fprintf(w, "data: %s\n\n", msg)
			flusher.Flush()
		}
	}
}
