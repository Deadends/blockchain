package main

import (
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"
    
    "github.com/nats-io/nats.go"
)

type EtherscanV2Collector struct {
    client *http.Client
    nats   *nats.Conn
    apiKey string
}

type V2Response struct {
    Status  string      `json:"status"`
    Message string      `json:"message"`
    Result  interface{} `json:"result"`
}

type V2Transaction struct {
    Hash        string `json:"hash"`
    From        string `json:"from"`
    To          string `json:"to"`
    Value       string `json:"value"`
    GasPrice    string `json:"gasPrice"`
    TimeStamp   string `json:"timeStamp"`
    BlockNumber string `json:"blockNumber"`
}

func main() {
    nc, err := nats.Connect("nats://localhost:4222")
    if err != nil {
        log.Fatal("NATS connection failed:", err)
    }
    defer nc.Close()
    
    collector := &EtherscanV2Collector{
        client: &http.Client{Timeout: 15 * time.Second},
        nats:   nc,
        apiKey: "NJV59PEAWNIA4ED4RMVWXA1E2YKWI3EZD5",
    }
    
    log.Println("🔗 Etherscan V2 API Collector Started")
    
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

func (c *EtherscanV2Collector) fetchLatestTransactions() error {
    // Get latest block number using V2 API
    blockNum, err := c.getLatestBlock()
    if err != nil {
        return err
    }
    
    log.Printf("📦 Latest block: %d", blockNum)
    
    // Get recent large transactions (whale transactions)
    whales, err := c.getWhaleTransactions()
    if err == nil {
        for _, tx := range whales {
            c.processTransaction(tx)
        }
    }
    
    return nil
}

func (c *EtherscanV2Collector) getLatestBlock() (int64, error) {
    url := fmt.Sprintf("https://api.etherscan.io/v2/api?chainid=1&module=proxy&action=eth_blockNumber&apikey=%s", c.apiKey)
    
    resp, err := c.client.Get(url)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var result V2Response
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return 0, err
    }
    
    blockHex := result.Result.(string)
    return strconv.ParseInt(blockHex[2:], 16, 64)
}

func (c *EtherscanV2Collector) getWhaleTransactions() ([]V2Transaction, error) {
    // Get transactions from known whale addresses
    whaleAddresses := []string{
        "0x3f5CE5FBFe3E9af3971dD833D26bA9b5C936f0bE", // Binance
        "0x28C6c06298d514Db089934071355E5743bf21d60", // Binance 2
        "0xd8dA6BF26964aF9D7eEd9e03E53415D37aA96045", // Vitalik
        "0x742d35Cc6634C0532925a3b8D4C9db96590c6C87", // Binance 3
    }
    
    var allTxs []V2Transaction
    
    for _, address := range whaleAddresses {
        txs, err := c.getAddressTransactions(address)
        if err != nil {
            continue
        }
        allTxs = append(allTxs, txs...)
    }
    
    return allTxs, nil
}

func (c *EtherscanV2Collector) getAddressTransactions(address string) ([]V2Transaction, error) {
    url := fmt.Sprintf("https://api.etherscan.io/v2/api?chainid=1&module=account&action=txlist&address=%s&startblock=0&endblock=99999999&page=1&offset=10&sort=desc&apikey=%s", 
        address, c.apiKey)
    
    resp, err := c.client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result struct {
        Status  string          `json:"status"`
        Message string          `json:"message"`
        Result  []V2Transaction `json:"result"`
    }
    
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    
    if result.Status != "1" {
        return nil, fmt.Errorf("API error: %s", result.Message)
    }
    
    return result.Result, nil
}

func (c *EtherscanV2Collector) processTransaction(tx V2Transaction) {
    // Convert values
    value := c.weiToEth(tx.Value)
    timestamp, _ := strconv.ParseInt(tx.TimeStamp, 10, 64)
    
    // Skip small transactions
    if value < 0.1 {
        return
    }
    
    // Create transaction event
    event := map[string]interface{}{
        "hash":     tx.Hash,
        "chain":    "ethereum",
        "from":     tx.From,
        "to":       tx.To,
        "value":    value,
        "block_ts": time.Unix(timestamp, 0),
        "source":   "etherscan_v2",
    }
    
    // Publish to processing pipeline
    data, _ := json.Marshal(event)
    c.nats.Publish("api.confirmed", data)
    
    log.Printf("📤 TX: %s, %.4f ETH, %s→%s", 
        tx.Hash[:10], value, tx.From[:8], tx.To[:8])
}

func (c *EtherscanV2Collector) weiToEth(weiStr string) float64 {
    if weiStr == "" || weiStr == "0" {
        return 0
    }
    
    wei, err := strconv.ParseFloat(weiStr, 64)
    if err != nil {
        return 0
    }
    
    return wei / 1e18
}