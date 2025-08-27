package main

import (
    "context"
    "log"
    "net/http"
    "time"
    
    "github.com/gin-gonic/gin"
    
    "blockchain-intel/internal/storage"
    "blockchain-intel/internal/broadcast"
)

func main() {
    // Simple initialization
    db, err := storage.NewDB("postgres://intel_user:intel_pass@localhost/blockchain_intel?sslmode=disable")
    if err != nil {
        log.Fatal("Database connection failed:", err)
    }
    
    if err := db.CreateTables(context.Background()); err != nil {
        log.Fatal("Failed to create tables:", err)
    }
    
    hub := broadcast.NewHub()
    go hub.Run()
    
    // Setup HTTP server
    r := gin.Default()
    
    // Serve static files
    r.Static("/static", "./web/frontend")
    
    // Routes
    r.GET("/", func(c *gin.Context) {
        c.File("./web/frontend/index.html")
    })
    
    r.GET("/advanced", func(c *gin.Context) {
        c.File("./web/frontend/modern-dashboard.html")
    })
    
    r.GET("/globe", func(c *gin.Context) {
        c.File("./web/frontend/globe-dashboard.html")
    })
    
    r.GET("/ws", hub.HandleWebSocket)
    
    // API endpoints
    r.GET("/api/v1/stats", func(c *gin.Context) {
        c.JSON(http.StatusOK, map[string]interface{}{
            "status": "running",
            "timestamp": time.Now().Unix(),
        })
    })
    
    log.Println("🚀 Blockchain Intelligence System started")
    log.Println("🌍 Advanced Dashboard: http://localhost:8083/advanced")
    log.Println("🌐 3D Globe Intelligence: http://localhost:8083/globe")
    log.Println("🔌 WebSocket: ws://localhost:8083/ws")
    
    if err := http.ListenAndServe(":8083", r); err != nil {
        log.Fatal("Server failed:", err)
    }
}