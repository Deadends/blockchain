package main

import (
    "context"
    "encoding/json"
    "log"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    "github.com/gin-gonic/gin"
    "github.com/nats-io/nats.go"
    
    "blockchain-intel/internal/storage"
    "blockchain-intel/internal/enrich"
    "blockchain-intel/internal/detector"
    "blockchain-intel/internal/broadcast"
)

type IntelSystem struct {
    db        *storage.DB
    nats      *nats.Conn
    enricher  *enrich.Enricher
    detector  *detector.RuleEngine
    hub       *broadcast.Hub
}

func main() {
    // Initialize components
    system, err := NewIntelSystem()
    if err != nil {
        log.Fatal("Failed to initialize system:", err)
    }
    defer system.Close()
    
    // Start background services
    ctx, cancel := context.WithCancel(context.Background())
    defer cancel()
    
    go system.hub.Run()
    go system.processEvents(ctx)
    
    // Setup HTTP server
    r := gin.Default()
    r.Static("/static", "./web/frontend")
    r.GET("/", func(c *gin.Context) {
        c.File("./web/frontend/index.html")
    })
    r.GET("/map", func(c *gin.Context) {
        c.File("./web/frontend/world-map.html")
    })
    r.GET("/intel", func(c *gin.Context) {
        c.File("./web/frontend/intelligence-dashboard.html")
    })
    r.GET("/advanced", func(c *gin.Context) {
        c.File("./web/frontend/modern-dashboard.html")
    })
    r.GET("/ws", system.hub.HandleWebSocket)
    
    // API endpoints
    api := r.Group("/api/v1")
    {
        api.GET("/stats", system.getStats)
        api.GET("/alerts", system.getAlerts)
        api.GET("/transactions", system.getTransactions)
        api.GET("/wallets/:address", system.getWallet)
    }
    
    // Start server
    port := os.Getenv("PORT")
    if port == "" {
        port = "8090"
    }
    
    srv := &http.Server{
        Addr:    ":" + port,
        Handler: r,
    }
    
    go func() {
        log.Println("🚀 Blockchain Intelligence System started")
        log.Println("📊 Dashboard: http://localhost:8090")
        log.Println("🌍 Advanced Dashboard: http://localhost:8090/advanced")
        log.Println("🔌 WebSocket: ws://localhost:8090/ws")
        log.Println("🔗 API: http://localhost:8090/api/v1")
        
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal("Server failed:", err)
        }
    }()
    
    // Graceful shutdown
    quit := make(chan os.Signal, 1)
    signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
    <-quit
    
    log.Println("Shutting down...")
    cancel()
    
    ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    srv.Shutdown(ctx)
}

func NewIntelSystem() (*IntelSystem, error) {
    // Database (optional)
    var db *storage.DB
    if dbURL := os.Getenv("DATABASE_URL"); dbURL != "" {
        var err error
        db, err = storage.NewDB(dbURL)
        if err != nil {
            log.Printf("Warning: Database connection failed, running without persistence: %v", err)
        } else {
            if err := db.CreateTables(context.Background()); err != nil {
                log.Printf("Warning: Database table creation failed: %v", err)
            }
        }
    } else {
        log.Println("No DATABASE_URL provided, running without persistence")
    }
    
    // NATS (optional)
    var nc *nats.Conn
    natsURL := os.Getenv("NATS_URL")
    if natsURL == "" {
        natsURL = "nats://localhost:4222"
    }
    
    var err error
    nc, err = nats.Connect(natsURL)
    if err != nil {
        log.Printf("Warning: NATS connection failed, some features disabled: %v", err)
    }
    
    // Enricher (optional)
    var enricher *enrich.Enricher
    if geoPath := os.Getenv("GEOIP_DB_PATH"); geoPath != "" {
        enricher, err = enrich.NewEnricher(geoPath)
        if err != nil {
            log.Printf("Warning: GeoIP database not found, enrichment disabled: %v", err)
        }
    }
    
    // Detector (optional)
    var detector *detector.RuleEngine
    if db != nil {
        detector = detector.NewRuleEngine(db)
    }
    
    // WebSocket hub (always available)
    hub := broadcast.NewHub()
    
    return &IntelSystem{
        db:       db,
        nats:     nc,
        enricher: enricher,
        detector: detector,
        hub:      hub,
    }, nil
}

func (s *IntelSystem) processEvents(ctx context.Context) {
    // Subscribe to mempool events
    s.nats.Subscribe("mempool.pending", func(msg *nats.Msg) {
        var pendingTx map[string]interface{}
        if err := json.Unmarshal(msg.Data, &pendingTx); err != nil {
            return
        }
        s.processPendingTransaction(ctx, pendingTx)
    })
    
    // Subscribe to confirmed transactions
    s.nats.Subscribe("api.confirmed", func(msg *nats.Msg) {
        var confirmedTx map[string]interface{}
        if err := json.Unmarshal(msg.Data, &confirmedTx); err != nil {
            return
        }
        s.processConfirmedTransaction(ctx, confirmedTx)
    })
    
    log.Println("Event processing started")
    <-ctx.Done()
}

func (s *IntelSystem) processPendingTransaction(ctx context.Context, data map[string]interface{}) {
    // Extract transaction data
    tx := &storage.Transaction{
        Hash:        data["hash"].(string),
        Chain:       "ethereum",
        FirstSeenTS: time.Now(),
    }
    
    if peerIP, ok := data["peer_ip"].(string); ok {
        tx.FirstSeenIP = peerIP
        
        // Enrich IP data
        if s.enricher != nil {
            if enrichData, err := s.enricher.EnrichIP(ctx, peerIP); err == nil {
                tx.IsVPN = enrichData.IsVPN || enrichData.IsTor
            }
        }
    }
    
    log.Printf("Pending: %s from %s", tx.Hash, tx.FirstSeenIP)
}

func (s *IntelSystem) processConfirmedTransaction(ctx context.Context, data map[string]interface{}) {
    // Create transaction record
    tx := &storage.Transaction{
        Hash:        getString(data, "hash"),
        Chain:       getString(data, "chain"),
        FromAddr:    getString(data, "from"),
        ToAddr:      getString(data, "to"),
        ValueFloat:  getFloat(data, "value"),
        USD:         getFloat(data, "usd"),
        FirstSeenIP: getString(data, "peer_ip"),
        IsVPN:       getBool(data, "is_vpn"),
        BlockTS:     time.Now(),
        FirstSeenTS: time.Now(),
    }
    
    // Extract tags
    if tags, ok := data["tags"].([]interface{}); ok {
        for _, tag := range tags {
            if tagStr, ok := tag.(string); ok {
                tx.Tags = append(tx.Tags, tagStr)
            }
        }
    }
    
    // Add country info as tag
    if country := getString(data, "country"); country != "" {
        tx.Tags = append(tx.Tags, "country:"+country)
    }
    
    // Enrich addresses if enricher available
    if s.enricher != nil {
        if fromTags, err := s.enricher.EnrichAddress(ctx, tx.FromAddr); err == nil {
            tx.Tags = append(tx.Tags, fromTags.Tags...)
        }
        if toTags, err := s.enricher.EnrichAddress(ctx, tx.ToAddr); err == nil {
            tx.Tags = append(tx.Tags, toTags.Tags...)
        }
    }
    
    // Store transaction (skip if database not available)
    if s.db != nil {
        if err := s.db.InsertTransaction(ctx, tx); err != nil {
            log.Printf("Failed to store transaction: %v", err)
        }
    }
    
    // Run detection rules
    if s.detector != nil {
        if err := s.detector.ProcessTransaction(ctx, tx); err != nil {
            log.Printf("Detection error: %v", err)
        }
    }
    
    // Always broadcast to WebSocket clients
    s.hub.BroadcastTransaction(tx)
    
    log.Printf("Confirmed: %s, $%.2f from %s", tx.Hash[:10], tx.USD, tx.FirstSeenIP)
}

func (s *IntelSystem) getStats(c *gin.Context) {
    stats := map[string]interface{}{
        "websocket": s.hub.GetStats(),
        "timestamp": time.Now().Unix(),
    }
    c.JSON(http.StatusOK, stats)
}

func (s *IntelSystem) getAlerts(c *gin.Context) {
    // Get recent alerts from database
    var alerts []*storage.Alert
    err := s.db.NewSelect().Model(&alerts).Order("created_at DESC").Limit(50).Scan(c.Request.Context())
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, alerts)
}

func (s *IntelSystem) getTransactions(c *gin.Context) {
    txs, err := s.db.GetRecentTransactions(c.Request.Context(), 100)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, txs)
}

func (s *IntelSystem) getWallet(c *gin.Context) {
    address := c.Param("address")
    
    var txs []*storage.Transaction
    err := s.db.NewSelect().Model(&txs).
        Where("from_addr = ? OR to_addr = ?", address, address).
        Order("first_seen_ts DESC").
        Limit(100).
        Scan(c.Request.Context())
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.JSON(http.StatusOK, gin.H{
        "address":      address,
        "transactions": txs,
    })
}

func getString(data map[string]interface{}, key string) string {
    if val, ok := data[key]; ok && val != nil {
        if str, ok := val.(string); ok {
            return str
        }
    }
    return ""
}

func getFloat(data map[string]interface{}, key string) float64 {
    if val, ok := data[key]; ok && val != nil {
        if f, ok := val.(float64); ok {
            return f
        }
    }
    return 0.0
}

func getBool(data map[string]interface{}, key string) bool {
    if val, ok := data[key]; ok && val != nil {
        if b, ok := val.(bool); ok {
            return b
        }
    }
    return false
}

func (s *IntelSystem) Close() {
    if s.nats != nil {
        s.nats.Close()
    }
    if s.db != nil {
        s.db.Close()
    }
}