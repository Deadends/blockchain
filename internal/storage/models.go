package storage

import (
    "time"
    "github.com/uptrace/bun"
)

type Transaction struct {
    bun.BaseModel `bun:"table:transactions"`
    
    Hash         string    `bun:"hash,pk" json:"hash"`
    Chain        string    `bun:"chain" json:"chain"`
    FromAddr     string    `bun:"from_addr" json:"from_addr"`
    ToAddr       string    `bun:"to_addr" json:"to_addr"`
    ValueBase    string    `bun:"value_base" json:"value_base"`
    ValueFloat   float64   `bun:"value_float" json:"value_float"`
    USD          float64   `bun:"usd" json:"usd"`
    BlockTS      time.Time `bun:"block_ts" json:"block_ts"`
    FirstSeenTS  time.Time `bun:"first_seen_ts" json:"first_seen_ts"`
    FirstSeenIP  string    `bun:"first_seen_ip" json:"first_seen_ip"`
    IsVPN        bool      `bun:"is_vpn" json:"is_vpn"`
    Tags         []string  `bun:"tags,type:jsonb" json:"tags"`
    CreatedAt    time.Time `bun:"created_at,default:current_timestamp" json:"created_at"`
}

type Wallet struct {
    bun.BaseModel `bun:"table:wallets"`
    
    Address   string    `bun:"address,pk" json:"address"`
    Tags      []string  `bun:"tags,type:text[]" json:"tags"`
    LastSeen  time.Time `bun:"last_seen" json:"last_seen"`
    CreatedAt time.Time `bun:"created_at,default:current_timestamp" json:"created_at"`
}

type Edge struct {
    bun.BaseModel `bun:"table:edges"`
    
    ID         int64     `bun:"id,pk,autoincrement" json:"id"`
    TxHash     string    `bun:"tx_hash" json:"tx_hash"`
    FromAddr   string    `bun:"from_addr" json:"from_addr"`
    ToAddr     string    `bun:"to_addr" json:"to_addr"`
    ValueFloat float64   `bun:"value_float" json:"value_float"`
    TS         time.Time `bun:"ts" json:"ts"`
    CreatedAt  time.Time `bun:"created_at,default:current_timestamp" json:"created_at"`
}

type IPSighting struct {
    bun.BaseModel `bun:"table:ip_sightings"`
    
    IP         string    `bun:"ip,pk" json:"ip"`
    FirstSeen  time.Time `bun:"first_seen" json:"first_seen"`
    LastSeen   time.Time `bun:"last_seen" json:"last_seen"`
    ASN        int       `bun:"asn" json:"asn"`
    ISP        string    `bun:"isp" json:"isp"`
    IsTor      bool      `bun:"is_tor" json:"is_tor"`
    IsVPN      bool      `bun:"is_vpn" json:"is_vpn"`
    GeoCountry string    `bun:"geo_country" json:"geo_country"`
    CreatedAt  time.Time `bun:"created_at,default:current_timestamp" json:"created_at"`
}

type Alert struct {
    bun.BaseModel `bun:"table:alerts"`
    
    ID        int64                  `bun:"id,pk,autoincrement" json:"id"`
    Kind      string                 `bun:"kind" json:"kind"`
    Score     float64                `bun:"score" json:"score"`
    Payload   map[string]interface{} `bun:"payload,type:jsonb" json:"payload"`
    CreatedAt time.Time              `bun:"created_at,default:current_timestamp" json:"created_at"`
}