package main

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Constants for health checks and security
const (
	writeWait  = 10 * time.Second
	pongWait   = 60 * time.Second
	pingPeriod = (pongWait * 9) / 10
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

type Hub struct {
	clients   map[*websocket.Conn]bool
	broadcast chan []byte
	mu        sync.RWMutex // Use RWMutex for better performance on status reads
}

func newHub() *Hub {
	return &Hub{
		clients:   make(map[*websocket.Conn]bool),
		broadcast: make(chan []byte),
	}
}

// GetCount returns the number of active connections safely
func (h *Hub) GetCount() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

func (h *Hub) run() {
	for msg := range h.broadcast {
		h.mu.Lock()
		for client := range h.clients {
			client.SetWriteDeadline(time.Now().Add(writeWait))
			if err := client.WriteMessage(websocket.TextMessage, msg); err != nil {
				client.Close()
				delete(h.clients, client)
			}
		}
		h.mu.Unlock()
	}
}

func main() {
	hub := newHub()
	go hub.run()

	mux := http.NewServeMux()

	// 1. JSON Status Endpoint
	// Explicitly defined first so it takes precedence over the wildcard
	mux.HandleFunc("GET /status", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"active_connections": hub.GetCount(),
			"status":             "online",
			"timestamp":          time.Now().Unix(),
		})
	})

	// 2. Wildcard WebSocket Route
	// The "/{path...}" syntax (Go 1.22+) captures everything else
	mux.HandleFunc("/{path...}", func(w http.ResponseWriter, r *http.Request) {
		// Only upgrade if it's a WebSocket request
		if !websocket.IsWebSocketUpgrade(r) {
			http.Error(w, "Not a websocket handshake", http.StatusBadRequest)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("upgrade error:", err)
			return
		}

		hub.mu.Lock()
		hub.clients[conn] = true
		hub.mu.Unlock()

		// Heartbeat and Read Loop
		go handleClient(conn, hub)
	})

	log.Println("Server running on :8181")
	log.Fatal(http.ListenAndServe(":8181", mux))
}

func handleClient(conn *websocket.Conn, hub *Hub) {
	log.Printf("INFO: Client connected.")
	// Ping/Pong logic
	conn.SetReadDeadline(time.Now().Add(pongWait))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(pongWait))
		return nil
	})

	// Local heartbeat ticker
	ticker := time.NewTicker(pingPeriod)
	go func() {
		defer ticker.Stop()
		for range ticker.C {
			if err := conn.WriteControl(websocket.PingMessage, []byte{}, time.Now().Add(writeWait)); err != nil {
				return
			}
		}
	}()

	defer func() {
		hub.mu.Lock()
		delete(hub.clients, conn)
		hub.mu.Unlock()
		conn.Close()
		log.Printf("INFO: Client disconnected.")
	}()

	for {
		_, message, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err,
				websocket.CloseNormalClosure,    // 1000
				websocket.CloseGoingAway,        // 1001
				websocket.CloseNoStatusReceived, // 1005
			) {
				log.Printf("ERROR: %v", err)
			}
			break
		}
		hub.broadcast <- message
	}
}
