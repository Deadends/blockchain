package main

import (
    "context"
    "encoding/json"
    "log"
    "net"
    "time"
    
    "github.com/ethereum/go-ethereum/ethclient"
    "github.com/ethereum/go-ethereum/rpc"
    "github.com/nats-io/nats.go"
    
    "blockchain-intel/internal/storage"
)

type MempoolCollector struct {
    ethClient *ethclient.Client
    rpcClient *rpc.Client
    nats      *nats.Conn
    db        *storage.DB
    nodeID    string
    region    string
}

type PendingTx struct {
    Hash        string    `json:"hash"`
    From        string    `json:"from"`
    To          string    `json:"to"`
    Value       string    `json:"value"`
    FirstSeen   time.Time `json:"first_seen"`
    PeerIP      string    `json:"peer_ip"`
    NodeID      string    `json:"node_id"`
    Region      string    `json:"region"`
}

func NewMempoolCollector(ethURL, natsURL, dbDSN, nodeID, region string) (*MempoolCollector, error) {
    ethClient, err := ethclient.Dial(ethURL)
    if err != nil {
        return nil, err
    }
    
    rpcClient, err := rpc.Dial(ethURL)
    if err != nil {
        return nil, err
    }
    
    nc, err := nats.Connect(natsURL)
    if err != nil {
        return nil, err
    }
    
    db, err := storage.NewDB(dbDSN)
    if err != nil {
        return nil, err
    }
    
    return &MempoolCollector{
        ethClient: ethClient,
        rpcClient: rpcClient,
        nats:      nc,
        db:        db,
        nodeID:    nodeID,
        region:    region,
    }, nil
}

func (mc *MempoolCollector) Start(ctx context.Context) error {
    // Subscribe to pending transactions
    ch := make(chan json.RawMessage)
    sub, err := mc.rpcClient.EthSubscribe(ctx, ch, "newPendingTransactions")
    if err != nil {
        return err
    }
    defer sub.Unsubscribe()
    
    log.Printf("Mempool collector started - Node: %s, Region: %s", mc.nodeID, mc.region)
    
    for {
        select {
        case <-ctx.Done():
            return ctx.Err()
        case err := <-sub.Err():
            log.Printf("Subscription error: %v", err)
            return err
        case txHash := <-ch:
            go mc.processPendingTx(ctx, string(txHash))
        }
    }
}

func (mc *MempoolCollector) processPendingTx(ctx context.Context, txHashRaw string) {
    var txHash string
    if err := json.Unmarshal([]byte(txHashRaw), &txHash); err != nil {
        return
    }
    
    // Get peer IP (simplified - would need custom Geth/Erigon build for real peer IP)
    peerIP := mc.getPeerIP(txHash)
    
    pendingTx := PendingTx{
        Hash:      txHash,
        FirstSeen: time.Now(),
        PeerIP:    peerIP,
        NodeID:    mc.nodeID,
        Region:    mc.region,
    }
    
    // Publish to NATS for processing
    data, _ := json.Marshal(pendingTx)
    mc.nats.Publish("mempool.pending", data)
    
    log.Printf("Pending tx: %s from IP: %s", txHash, peerIP)
}

func (mc *MempoolCollector) getPeerIP(txHash string) string {
    // In production, this would require custom node modifications
    // to expose peer information. For now, return placeholder
    return "192.168.1.100"
}

func main() {
    collector, err := NewMempoolCollector(
        "ws://localhost:8546",  // Geth WebSocket
        "nats://localhost:4222",
        "postgres://user:pass@localhost/blockchain_intel?sslmode=disable",
        "node-us-east-1",
        "us-east",
    )
    if err != nil {
        log.Fatal(err)
    }
    
    ctx := context.Background()
    if err := collector.Start(ctx); err != nil {
        log.Fatal(err)
    }
}