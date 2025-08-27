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

func main() {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        log.Fatal("NATS failed:", err)
    }
    defer nc.Close()
    
    apiKey := "7eee31bc8d864a62a94b7c98324e1bf8"
    url := fmt.Sprintf("https://mainnet.infura.io/v3/%s", apiKey)
    
    log.Println("🔗 Infura Collector Started - Real Ethereum Data")
    
    client := &http.Client{Timeout: 10 * time.Second}
    
    ticker := time.NewTicker(8 * time.Second)
    defer ticker.Stop()
    
    for {
        select {
        case <-ticker.C:
            blockNum, _ := getLatestBlock(client, url)
            txs, _ := getBlockTransactions(client, url, blockNum)
            
            log.Printf("📦 Block %d: %d transactions", blockNum, len(txs))
            
            for _, tx := range txs {
                processTransaction(nc, tx)
            }
        }
    }
}

func getLatestBlock(client *http.Client, url string) (int64, error) {
    payload := map[string]interface{}{
        "jsonrpc": "2.0",
        "method":  "eth_blockNumber",
        "params":  []interface{}{},
        "id":      1,
    }
    
    var result struct {
        Result string `json:"result"`
    }
    
    makeRequest(client, url, payload, &result)
    blockNum, _ := strconv.ParseInt(result.Result[2:], 16, 64)
    return blockNum, nil
}

func getBlockTransactions(client *http.Client, url string, blockNum int64) ([]map[string]interface{}, error) {
    payload := map[string]interface{}{
        "jsonrpc": "2.0",
        "method":  "eth_getBlockByNumber",
        "params":  []interface{}{fmt.Sprintf("0x%x", blockNum), true},
        "id":      1,
    }
    
    var result struct {
        Result struct {
            Transactions []map[string]interface{} `json:"transactions"`
        } `json:"result"`
    }
    
    makeRequest(client, url, payload, &result)
    return result.Result.Transactions, nil
}

func makeRequest(client *http.Client, url string, payload map[string]interface{}, result interface{}) {
    data, _ := json.Marshal(payload)
    resp, _ := client.Post(url, "application/json", bytes.NewBuffer(data))
    if resp != nil {
        defer resp.Body.Close()
        json.NewDecoder(resp.Body).Decode(result)
    }
}

func processTransaction(nc *nats.Conn, tx map[string]interface{}) {
    value := hexToFloat(tx["value"].(string))
    
    if value < 0.01 {
        return
    }
    
    event := map[string]interface{}{
        "hash":     tx["hash"],
        "chain":    "ethereum", 
        "from":     tx["from"],
        "to":       tx["to"],
        "value":    value,
        "block_ts": time.Now(),
        "source":   "infura",
    }
    
    data, _ := json.Marshal(event)
    nc.Publish("api.confirmed", data)
    
    log.Printf("📤 TX: %s, %.4f ETH", tx["hash"].(string)[:10], value)
}

func hexToFloat(hexStr string) float64 {
    if hexStr == "0x" || hexStr == "" {
        return 0
    }
    val, _ := strconv.ParseInt(hexStr[2:], 16, 64)
    return float64(val) / 1e18
}