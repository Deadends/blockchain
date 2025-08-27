package broadcast

import (
    "encoding/json"
    "log"
    "net/http"
    "sync"
    
    "github.com/gorilla/websocket"
    "github.com/gin-gonic/gin"
    
    "blockchain-intel/internal/storage"
)

type Hub struct {
    clients    map[*Client]bool
    broadcast  chan []byte
    register   chan *Client
    unregister chan *Client
    mu         sync.RWMutex
}

type Client struct {
    hub  *Hub
    conn *websocket.Conn
    send chan []byte
}

type Message struct {
    Type      string      `json:"type"`
    Timestamp int64       `json:"timestamp"`
    Data      interface{} `json:"data"`
}

var upgrader = websocket.Upgrader{
    CheckOrigin: func(r *http.Request) bool {
        return true // Allow all origins in development
    },
}

func NewHub() *Hub {
    return &Hub{
        clients:    make(map[*Client]bool),
        broadcast:  make(chan []byte),
        register:   make(chan *Client),
        unregister: make(chan *Client),
    }
}

func (h *Hub) Run() {
    for {
        select {
        case client := <-h.register:
            h.mu.Lock()
            h.clients[client] = true
            h.mu.Unlock()
            log.Printf("Client connected. Total: %d", len(h.clients))
            
        case client := <-h.unregister:
            h.mu.Lock()
            if _, ok := h.clients[client]; ok {
                delete(h.clients, client)
                close(client.send)
            }
            h.mu.Unlock()
            log.Printf("Client disconnected. Total: %d", len(h.clients))
            
        case message := <-h.broadcast:
            h.mu.RLock()
            for client := range h.clients {
                select {
                case client.send <- message:
                default:
                    delete(h.clients, client)
                    close(client.send)
                }
            }
            h.mu.RUnlock()
        }
    }
}

func (h *Hub) BroadcastTransaction(tx *storage.Transaction) {
    msg := Message{
        Type:      "transaction",
        Timestamp: tx.FirstSeenTS.Unix(),
        Data:      tx,
    }
    
    data, err := json.Marshal(msg)
    if err != nil {
        log.Printf("Failed to marshal transaction: %v", err)
        return
    }
    
    select {
    case h.broadcast <- data:
    default:
        log.Println("Broadcast channel full, dropping message")
    }
}

func (h *Hub) BroadcastAlert(alert *storage.Alert) {
    msg := Message{
        Type:      "alert",
        Timestamp: alert.CreatedAt.Unix(),
        Data:      alert,
    }
    
    data, err := json.Marshal(msg)
    if err != nil {
        log.Printf("Failed to marshal alert: %v", err)
        return
    }
    
    select {
    case h.broadcast <- data:
    default:
        log.Println("Broadcast channel full, dropping message")
    }
}

func (h *Hub) HandleWebSocket(c *gin.Context) {
    conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
    if err != nil {
        log.Printf("WebSocket upgrade error: %v", err)
        return
    }
    
    client := &Client{
        hub:  h,
        conn: conn,
        send: make(chan []byte, 256),
    }
    
    client.hub.register <- client
    
    go client.writePump()
    go client.readPump()
}

func (c *Client) readPump() {
    defer func() {
        c.hub.unregister <- c
        c.conn.Close()
    }()
    
    for {
        _, _, err := c.conn.ReadMessage()
        if err != nil {
            if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
                log.Printf("WebSocket error: %v", err)
            }
            break
        }
    }
}

func (c *Client) writePump() {
    defer c.conn.Close()
    
    for {
        select {
        case message, ok := <-c.send:
            if !ok {
                c.conn.WriteMessage(websocket.CloseMessage, []byte{})
                return
            }
            
            if err := c.conn.WriteMessage(websocket.TextMessage, message); err != nil {
                log.Printf("WebSocket write error: %v", err)
                return
            }
        }
    }
}

func (h *Hub) GetStats() map[string]interface{} {
    h.mu.RLock()
    defer h.mu.RUnlock()
    
    return map[string]interface{}{
        "connected_clients": len(h.clients),
        "broadcast_queue":   len(h.broadcast),
    }
}