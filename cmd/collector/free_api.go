package main

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"
    
    "github.com/nats-io/nats.go"
)

type FreeAPICollector struct {
    client *http.Client
    nats   *nats.Conn
}

func main() {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        log.Fatal("NATS connection failed:", err)
    }
    defer nc.Close()
    
    collector := &FreeAPICollector{
        client: &http.Client{Timeout: 10 * time.Second},
        nats:   nc,
    }
    
    log.Println("🔗 Starting Free API Collector...")
    
    ticker := time.NewTicker(10 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            if err := collector.fetchLatestTransactions(); err != nil {
                log.Printf("Error: %v", err)
            }
        }
    }
}

func (c *FreeAPICollector) fetchLatestTransactions() error {
    // Get latest block
    blockNum, err := c.getLatestBlock()
    if err != nil {
        return err
    }
    
    log.Printf("📦 Latest block: %d", blockNum)
    
    // Get block transactions
    txs, err := c.getBlockTransactions(blockNum)
    if err != nil {
        return err
    }
    
    log.Printf("📊 Found %d transactions", len(txs))
    
    // Process each transaction
    for _, tx := range txs {
        c.processTransaction(tx)
    }
    
    return nil
}

func (c *FreeAPICollector) getLatestBlock() (int64, error) {
    resp, err := c.client.Get("https://cloudflare-eth.com/v1/mainnet")
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var result map[string]interface{}
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return 0, err
    }
    
    blockHex := result["result"].(string)
    return strconv.ParseInt(blockHex[2:], 16, 64)
}

func (c *FreeAPICollector) getBlockTransactions(blockNum int64) ([]map[string]interface{}, error) {
    url := fmt.Sprintf("https://cloudflare-eth.com/v1/mainnet")
    
    payload := map[string]interface{}{
        "jsonrpc": "2.0",
        "method":  "eth_getBlockByNumber",
        "params":  []interface{}{fmt.Sprintf("0x%x", blockNum), true},
        "id":      1,
    }
    
    payloadBytes, _ := json.Marshal(payload)
    resp, err := c.client.Post(url, "application/json", bytes.NewBuffer(payloadBytes))
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result struct {
        Result struct {
            Transactions []map[string]interface{} `json:"transactions"`
        } `json:"result"`
    }
    
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    
    return result.Result.Transactions, nil
}

func (c *FreeAPICollector) processTransaction(tx map[string]interface{}) {
    // Convert hex values
    valueHex := tx["value"].(string)
    value, _ := strconv.ParseInt(valueHex[2:], 16, 64)
    
    // Create transaction event
    event := map[string]interface{}{
        "hash":     tx["hash"],
        "chain":    "ethereum",
        "from":     tx["from"],
        "to":       tx["to"],
        "value":    float64(value) / 1e18, // Wei to ETH
        "block_ts": time.Now(),
        "source":   "free_api",
    }
    
    // Publish to processing pipeline
    data, _ := json.Marshal(event)
    c.nats.Publish("api.confirmed", data)
    
    log.Printf("📤 TX: %s, %.6f ETH", tx["hash"], float64(value)/1e18)
}