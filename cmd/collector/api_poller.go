package main

import (
    "context"
    "encoding/json"
    "fmt"
    "log"
    "net/http"
    "strconv"
    "time"
    
    "github.com/nats-io/nats.go"
    "blockchain-intel/internal/storage"
)

type APIPoller struct {
    client    *http.Client
    nats      *nats.Conn
    db        *storage.DB
    apiKey    string
    lastBlock int64
}

type EtherscanTx struct {
    Hash             string `json:"hash"`
    From             string `json:"from"`
    To               string `json:"to"`
    Value            string `json:"value"`
    GasPrice         string `json:"gasPrice"`
    TimeStamp        string `json:"timeStamp"`
    BlockNumber      string `json:"blockNumber"`
    IsError          string `json:"isError"`
}

type EtherscanResponse struct {
    Status  string        `json:"status"`
    Message string        `json:"message"`
    Result  []EtherscanTx `json:"result"`
}

func NewAPIPoller(natsURL, dbDSN, apiKey string) (*APIPoller, error) {
    nc, err := nats.Connect(natsURL)
    if err != nil {
        return nil, err
    }
    
    db, err := storage.NewDB(dbDSN)
    if err != nil {
        return nil, err
    }
    
    return &APIPoller{
        client: &http.Client{Timeout: 30 * time.Second},
        nats:   nc,
        db:     db,
        apiKey: apiKey,
    }, nil
}

func (ap *APIPoller) Start(ctx context.Context) error {
    ticker := time.NewTicker(15 * time.Second) // Etherscan rate limit
    defer ticker.Stop()
    
    log.Println("API Poller started")
    
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case <-ticker.C:
            if err := ap.pollLatestTransactions(ctx); err != nil {
                log.Printf("Poll error: %v", err)
            }
        }
    }
}

func (ap *APIPoller) pollLatestTransactions(ctx context.Context) error {
    // Get latest block number
    blockNum, err := ap.getLatestBlock()
    if err != nil {
        return err
    }
    
    if blockNum <= ap.lastBlock {
        return nil
    }
    
    // Poll transactions from new blocks
    for block := ap.lastBlock + 1; block <= blockNum; block++ {
        txs, err := ap.getBlockTransactions(block)
        if err != nil {
            continue
        }
        
        for _, tx := range txs {
            ap.processTransaction(ctx, tx, block)
        }
    }
    
    ap.lastBlock = blockNum
    return nil
}

func (ap *APIPoller) getLatestBlock() (int64, error) {
    url := fmt.Sprintf("https://api.etherscan.io/api?module=proxy&action=eth_blockNumber&apikey=%s", ap.apiKey)
    
    resp, err := ap.client.Get(url)
    if err != nil {
        return 0, err
    }
    defer resp.Body.Close()
    
    var result struct {
        Result string `json:"result"`
    }
    
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return 0, err
    }
    
    return strconv.ParseInt(result.Result[2:], 16, 64) // Remove 0x prefix
}

func (ap *APIPoller) getBlockTransactions(blockNum int64) ([]EtherscanTx, error) {
    url := fmt.Sprintf("https://api.etherscan.io/api?module=proxy&action=eth_getBlockByNumber&tag=0x%x&boolean=true&apikey=%s", 
        blockNum, ap.apiKey)
    
    resp, err := ap.client.Get(url)
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var result struct {
        Result struct {
            Transactions []EtherscanTx `json:"transactions"`
        } `json:"result"`
    }
    
    if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
        return nil, err
    }
    
    return result.Result.Transactions, nil
}

func (ap *APIPoller) processTransaction(ctx context.Context, tx EtherscanTx, blockNum int64) {
    if tx.IsError == "1" {
        return
    }
    
    // Convert hex values
    value, _ := strconv.ParseInt(tx.Value[2:], 16, 64)
    timestamp, _ := strconv.ParseInt(tx.TimeStamp, 10, 64)
    
    // Create transaction event
    event := map[string]interface{}{
        "hash":       tx.Hash,
        "chain":      "ethereum",
        "from":       tx.From,
        "to":         tx.To,
        "value":      float64(value) / 1e18, // Convert wei to ETH
        "block_ts":   time.Unix(timestamp, 0),
        "block_num":  blockNum,
        "source":     "etherscan",
    }
    
    // Publish to processing pipeline
    data, _ := json.Marshal(event)
    ap.nats.Publish("api.confirmed", data)
    
    log.Printf("Confirmed tx: %s, value: %.6f ETH", tx.Hash, float64(value)/1e18)
}

func main() {
    poller, err := NewAPIPoller(
        "nats://localhost:4222",
        "postgres://intel_user:intel_pass@localhost/blockchain_intel?sslmode=disable",
        "NJV59PEAWNIA4ED4RMVWXA1E2YKWI3EZD5",
    )
    if err != nil {
        log.Fatal(err)
    }
    
    ctx := context.Background()
    if err := poller.Start(ctx); err != nil {
        log.Fatal(err)
    }
}