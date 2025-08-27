package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"log"
	"math"
	"net/http"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type Transaction struct {
	Hash      string   `json:"hash"`
	Chain     string   `json:"chain"`
	FromAddr  string   `json:"from_addr"`
	ToAddr    string   `json:"to_addr"`
	USD       float64  `json:"usd"`
	Country   string   `json:"country"`
	IsVPN     bool     `json:"is_vpn"`
	IsTor     bool     `json:"is_tor"`
	Tags      []string `json:"tags"`
	Timestamp int64    `json:"timestamp"`
	FromLat   float64  `json:"from_lat"`
	FromLng   float64  `json:"from_lng"`
	ToLat     float64  `json:"to_lat"`
	ToLng     float64  `json:"to_lng"`
}

type Message struct {
	Type string      `json:"type"`
	Data interface{} `json:"data"`
}

type Hub struct {
	clients    map[*websocket.Conn]bool
	broadcast  chan []byte
	register   chan *websocket.Conn
	unregister chan *websocket.Conn
	mu         sync.RWMutex
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

var (
	locations = []struct {
		country string
		lat     float64
		lng     float64
	}{
		{"US", 39.8283, -98.5795},
		{"CN", 35.8617, 104.1954},
		{"RU", 61.5240, 105.3188},
		{"DE", 51.1657, 10.4515},
		{"GB", 55.3781, -3.4360},
		{"JP", 36.2048, 138.2529},
		{"KR", 35.9078, 127.7669},
		{"IN", 20.5937, 78.9629},
		{"BR", -14.2350, -51.9253},
		{"CA", 56.1304, -106.3468},
		{"FR", 46.6034, 2.2137},
		{"AU", -25.2744, 133.7751},
		{"IT", 41.8719, 12.5674},
		{"ES", 40.4637, -3.7492},
		{"NL", 52.1326, 5.2913},
	}
	
	exchanges = []string{"binance", "coinbase", "kraken", "bitfinex", "huobi", "okex", "bybit"}
	mixers    = []string{"tornado_cash", "mixer", "tumbler", "privacy_pool"}
)

func main() {
	hub := &Hub{
		clients:    make(map[*websocket.Conn]bool),
		broadcast:  make(chan []byte),
		register:   make(chan *websocket.Conn),
		unregister: make(chan *websocket.Conn),
	}

	go hub.run()
	go generateTransactions(hub)

	http.HandleFunc("/", serveHome)
	http.HandleFunc("/ws", hub.handleWebSocket)

	log.Println("Blockchain Intelligence Server started")
	log.Println("Dashboard: http://localhost:8090")
	log.Println("WebSocket: ws://localhost:8090/ws")

	log.Fatal(http.ListenAndServe(":8090", nil))
}

func (h *Hub) run() {
	for {
		select {
		case conn := <-h.register:
			h.mu.Lock()
			h.clients[conn] = true
			h.mu.Unlock()
			log.Printf("Client connected. Total: %d", len(h.clients))

		case conn := <-h.unregister:
			h.mu.Lock()
			if _, ok := h.clients[conn]; ok {
				delete(h.clients, conn)
				conn.Close()
			}
			h.mu.Unlock()
			log.Printf("Client disconnected. Total: %d", len(h.clients))

		case message := <-h.broadcast:
			h.mu.RLock()
			for conn := range h.clients {
				if err := conn.WriteMessage(websocket.TextMessage, message); err != nil {
					delete(h.clients, conn)
					conn.Close()
				}
			}
			h.mu.RUnlock()
		}
	}
}

func (h *Hub) handleWebSocket(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Printf("WebSocket upgrade error: %v", err)
		return
	}

	h.register <- conn

	go func() {
		defer func() {
			h.unregister <- conn
		}()

		for {
			_, _, err := conn.ReadMessage()
			if err != nil {
				break
			}
		}
	}()
}

func generateTransactions(hub *Hub) {
	for {
		tx := generateTransaction()
		
		msg := Message{
			Type: "transaction",
			Data: tx,
		}

		data, err := json.Marshal(msg)
		if err != nil {
			log.Printf("Failed to marshal transaction: %v", err)
			continue
		}

		select {
		case hub.broadcast <- data:
		default:
		}

		log.Printf("TX: %s -> %s ($%.2f) %s->%s", 
			tx.FromAddr[:10], tx.ToAddr[:10], tx.USD, tx.Country, getRandomLocation().country)

		time.Sleep(time.Duration(1000+int(math.Abs(float64(time.Now().UnixNano()%3000)))) * time.Millisecond)
	}
}

func generateTransaction() Transaction {
	fromLoc := getRandomLocation()
	toLoc := getRandomLocation()
	
	// Ensure different locations
	for toLoc.country == fromLoc.country {
		toLoc = getRandomLocation()
	}

	tx := Transaction{
		Hash:      generateHash(),
		Chain:     "ethereum",
		FromAddr:  generateAddress(),
		ToAddr:    generateAddress(),
		USD:       generateAmount(),
		Country:   fromLoc.country,
		IsVPN:     false,
		IsTor:     false,
		Tags:      []string{},
		Timestamp: time.Now().Unix(),
		FromLat:   fromLoc.lat,
		FromLng:   fromLoc.lng,
		ToLat:     toLoc.lat,
		ToLng:     toLoc.lng,
	}

	// Add special transaction types based on time patterns
	now := time.Now()
	switch now.Second() % 15 {
	case 0: // Whale transaction
		tx.USD = 1000000 + float64(now.UnixNano()%5000000)
		tx.Tags = append(tx.Tags, "whale")
	case 3: // Exchange transaction
		tx.Tags = append(tx.Tags, exchanges[now.UnixNano()%int64(len(exchanges))])
		tx.USD = 500000 + float64(now.UnixNano()%1000000)
	case 6: // Mixer transaction
		tx.Tags = append(tx.Tags, mixers[now.UnixNano()%int64(len(mixers))])
		tx.IsVPN = true
		tx.USD = 100000 + float64(now.UnixNano()%500000)
	case 9: // VPN/Tor transaction
		tx.IsTor = true
		tx.Tags = append(tx.Tags, "tor", "privacy")
		tx.USD = 50000 + float64(now.UnixNano()%200000)
	}

	return tx
}

func generateHash() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return "0x" + hex.EncodeToString(bytes)
}

func generateAddress() string {
	bytes := make([]byte, 20)
	rand.Read(bytes)
	return "0x" + hex.EncodeToString(bytes)
}

func generateAmount() float64 {
	now := time.Now()
	base := float64(now.UnixNano()%100000) + 1000
	return base
}

func getRandomLocation() struct {
	country string
	lat     float64
	lng     float64
} {
	now := time.Now()
	return locations[now.UnixNano()%int64(len(locations))]
}

func serveHome(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "heatmap.html")
}