package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/nats-io/nats.go"
)

type SimulatedTransaction struct {
	Hash      string  `json:"hash"`
	Chain     string  `json:"chain"`
	From      string  `json:"from"`
	To        string  `json:"to"`
	Value     float64 `json:"value"`
	USD       float64 `json:"usd"`
	PeerIP    string  `json:"peer_ip"`
	Country   string  `json:"country"`
	IsVPN     bool    `json:"is_vpn"`
	IsTor     bool    `json:"is_tor"`
	Tags      []string `json:"tags"`
}

var (
	countries = []string{"US", "CN", "RU", "DE", "GB", "JP", "KR", "IN", "BR", "CA"}
	ips = []string{
		"192.168.1.100", "10.0.0.50", "172.16.0.25", "203.0.113.45",
		"198.51.100.78", "185.220.101.32", "91.198.174.192", "37.187.96.66",
		"104.244.72.115", "162.247.74.201", "95.216.181.99", "46.166.139.111",
	}
	exchanges = []string{"binance", "coinbase", "kraken", "bitfinex", "huobi"}
	mixers = []string{"tornado_cash", "mixer", "tumbler"}
)

func main() {
	nc, err := nats.Connect("nats://localhost:4222")
	if err != nil {
		log.Fatal("Failed to connect to NATS:", err)
	}
	defer nc.Close()

	log.Println("🎲 Data Simulator started - generating blockchain intelligence data")
	
	ctx := context.Background()
	
	// Generate transactions every 2-5 seconds
	go func() {
		for {
			tx := generateTransaction()
			data, _ := json.Marshal(tx)
			
			// Send to confirmed transactions topic
			nc.Publish("api.confirmed", data)
			
			log.Printf("📊 Generated: %s -> %s ($%.2f) from %s (%s)", 
				tx.From[:8], tx.To[:8], tx.USD, tx.Country, tx.PeerIP)
			
			time.Sleep(time.Duration(2+rand.Intn(3)) * time.Second)
		}
	}()
	
	// Generate whale transactions occasionally
	go func() {
		for {
			time.Sleep(time.Duration(15+rand.Intn(30)) * time.Second)
			tx := generateWhaleTransaction()
			data, _ := json.Marshal(tx)
			nc.Publish("api.confirmed", data)
			log.Printf("🐋 WHALE: %s -> %s ($%.2f) from %s", 
				tx.From[:8], tx.To[:8], tx.USD, tx.Country)
		}
	}()
	
	// Generate suspicious activity
	go func() {
		for {
			time.Sleep(time.Duration(20+rand.Intn(40)) * time.Second)
			tx := generateSuspiciousTransaction()
			data, _ := json.Marshal(tx)
			nc.Publish("api.confirmed", data)
			log.Printf("🚨 SUSPICIOUS: %s -> %s ($%.2f) [%v]", 
				tx.From[:8], tx.To[:8], tx.USD, tx.Tags)
		}
	}()
	
	select {}
}

func generateTransaction() SimulatedTransaction {
	return SimulatedTransaction{
		Hash:    fmt.Sprintf("0x%x", rand.Int63()),
		Chain:   "ethereum",
		From:    fmt.Sprintf("0x%040x", rand.Int63()),
		To:      fmt.Sprintf("0x%040x", rand.Int63()),
		Value:   rand.Float64() * 10,
		USD:     rand.Float64() * 20000,
		PeerIP:  ips[rand.Intn(len(ips))],
		Country: countries[rand.Intn(len(countries))],
		IsVPN:   rand.Float32() < 0.1,
		IsTor:   rand.Float32() < 0.05,
		Tags:    []string{},
	}
}

func generateWhaleTransaction() SimulatedTransaction {
	tx := generateTransaction()
	tx.USD = 1000000 + rand.Float64()*5000000 // $1M - $6M
	tx.Tags = append(tx.Tags, "whale")
	return tx
}

func generateSuspiciousTransaction() SimulatedTransaction {
	tx := generateTransaction()
	
	// Random suspicious activity
	switch rand.Intn(4) {
	case 0:
		tx.Tags = append(tx.Tags, exchanges[rand.Intn(len(exchanges))])
		tx.USD = 500000 + rand.Float64()*1000000
	case 1:
		tx.Tags = append(tx.Tags, mixers[rand.Intn(len(mixers))])
		tx.IsVPN = true
		tx.USD = 100000 + rand.Float64()*500000
	case 2:
		tx.IsTor = true
		tx.Tags = append(tx.Tags, "tor", "privacy")
		tx.USD = 50000 + rand.Float64()*200000
	case 3:
		tx.Tags = append(tx.Tags, "burst_activity")
		tx.USD = 200000 + rand.Float64()*800000
	}
	
	return tx
}