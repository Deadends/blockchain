package main

import (
    "bytes"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"
    
    "github.com/nats-io/nats.go"
)

type AlchemyCollector struct {
    client *http.Client
    nats   *nats.Conn
    apiKey string
    url    string
}

func main() {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        log.Fatal("NATS connection failed:", err)
    }
    defer nc.Close()
    
    collector := &AlchemyCollector{
        client: &http.Client{Timeout: 10 * time.Second},
        nats:   nc,
        apiKey: "aIQh3PrjjpMawQu_Ac7Jh",
        url:    "https://eth-mainnet.g.alchemy.com/v2/aIQh3PrjjpMawQu_Ac7Jh",
    }
    
    log.Println("🔗 Alchemy Collector Started - Real Ethereum Data")
    
    ticker := time.NewTicker(5 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            if err := collector.fetchLatestBlock(); err != nil {
                log.Printf("Error: %v", err)
            }
        }
    }
}

func (c *AlchemyCollector) fetchLatestBlock() error {
    // Get latest block number
    blockNum, err := c.getLatestBlockNumber()
    if err != nil {
        return err
    }
    
    // Get block with transactions
    block, err := c.getBlockWithTransactions(blockNum)
    if err != nil {
        return err
    }
    
    log.Printf("📦 Block %d: %d transactions", blockNum, len(block.Transactions))
    
    // Process transactions
    for _, tx := range block.Transactions {
        c.processTransaction(tx)
    }
    
    return nil
}

func (c *AlchemyCollector) getLatestBlockNumber() (int64, error) {
    payload := map[string]interface{}{
        "jsonrpc": "2.0",
        "method":  "eth_blockNumber",
        "params":  []interface{}{},
        "id":      1,
    }
    
    var result struct {
        Result string `json:"result"`
    }
    
    if err := c.makeRequest(payload, &result); err != nil {
        return 0, err
    }
    
    return strconv.ParseInt(result.Result[2:], 16, 64)
}

func (c *AlchemyCollector) getBlockWithTransactions(blockNum int64) (*Block, error) {
    payload := map[string]interface{}{
        "jsonrpc": "2.0",
        "method":  "eth_getBlockByNumber",
        "params":  []interface{}{fmt.Sprintf("0x%x", blockNum), true},
        "id":      1,
    }
    
    var result struct {
        Result Block `json:"result"`
    }
    
    if err := c.makeRequest(payload, &result); err != nil {
        return nil, err
    }
    
    return &result.Result, nil
}

func (c *AlchemyCollector) makeRequest(payload map[string]interface{}, result interface{}) error {
    payloadBytes, _ := json.Marshal(payload)
    
    resp, err := c.client.Post(c.url, "application/json", bytes.NewBuffer(payloadBytes))
    if err != nil {
        return err
    }
    defer resp.Body.Close()
    
    return json.NewDecoder(resp.Body).Decode(result)
}

func (c *AlchemyCollector) processTransaction(tx Transaction) {
    // Convert hex values
    value := c.hexToFloat(tx.Value)
    gasPrice := c.hexToFloat(tx.GasPrice)
    
    // Skip zero-value transactions
    if value == 0 {
        return
    }
    
    // Create transaction event
    event := map[string]interface{}{
        "hash":      tx.Hash,
        "chain":     "ethereum",
        "from":      tx.From,
        "to":        tx.To,
        "value":     value,
        "gas_price": gasPrice,
        "block_ts":  time.Now(),
        "source":    "alchemy",
    }
    
    // Publish to processing pipeline
    data, _ := json.Marshal(event)
    c.nats.Publish("api.confirmed", data)
    
    log.Printf("📤 TX: %s, %.6f ETH, %s→%s", 
        tx.Hash[:10], value, tx.From[:8], tx.To[:8])
}

func (c *AlchemyCollector) hexToFloat(hexStr string) float64 {
    if hexStr == "0x" || hexStr == "" {
        return 0
    }
    
    val, err := strconv.ParseInt(hexStr[2:], 16, 64)
    if err != nil {
        return 0
    }
    
    return float64(val) / 1e18 // Wei to ETH
}

type Block struct {
    Number       string        `json:"number"`
    Timestamp    string        `json:"timestamp"`
    Transactions []Transaction `json:"transactions"`
}

type Transaction struct {
    Hash     string `json:"hash"`
    From     string `json:"from"`
    To       string `json:"to"`
    Value    string `json:"value"`
    GasPrice string `json:"gasPrice"`
}