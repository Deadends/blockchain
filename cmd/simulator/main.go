package main

import (
    "encoding/json"
    "log"
    "math/rand"
    "time"
    
    "github.com/nats-io/nats.go"
)

func main() {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        log.Fatal("Failed to connect to NATS:", err)
    }
    defer nc.Close()
    
    log.Println("🎲 Transaction Simulator Started")
    
    ticker := time.NewTicker(2 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            tx := generateRandomTransaction()
            data, _ := json.Marshal(tx)
            nc.Publish("api.confirmed", data)
            log.Printf("📤 Generated: %s, $%.2f", tx["hash"], tx["value"])
        }
    }
}

func generateRandomTransaction() map[string]interface{} {
    addresses := []string{
        "0x742d35Cc6634C0532925a3b8D4C9db96590c6C87",
        "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045",
        "0x3f5CE5FBFe3E9af3971dD833D26bA9b5C936f0bE",
    }
    
    value := rand.Float64() * 1000000
    if rand.Float64() < 0.05 {
        value = 1000000 + rand.Float64()*5000000
    }
    
    return map[string]interface{}{
        "hash":     generateRandomHash(),
        "chain":    "ethereum",
        "from":     addresses[rand.Intn(len(addresses))],
        "to":       addresses[rand.Intn(len(addresses))],
        "value":    value / 2000,
        "block_ts": time.Now(),
        "source":   "simulator",
    }
}

func generateRandomHash() string {
    chars := "0123456789abcdef"
    hash := "0x"
    for i := 0; i < 64; i++ {
        hash += string(chars[rand.Intn(len(chars))])
    }
    return hash
}