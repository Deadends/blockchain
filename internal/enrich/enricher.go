package enrich

import (
    "context"
    "encoding/json"
    "net"
    "net/http"
    "strings"
    "time"
    
    "github.com/oschwald/geoip2-golang"
    "github.com/patrickmn/go-cache"
)

type Enricher struct {
    geoipDB    *geoip2.Reader
    cache      *cache.Cache
    client     *http.Client
    torExits   map[string]bool
    vpnRanges  map[string]bool
}

type EnrichmentData struct {
    IP         string `json:"ip"`
    Country    string `json:"country"`
    ASN        int    `json:"asn"`
    ISP        string `json:"isp"`
    IsTor      bool   `json:"is_tor"`
    IsVPN      bool   `json:"is_vpn"`
    IsCloud    bool   `json:"is_cloud"`
}

type AddressTags struct {
    Address string   `json:"address"`
    Tags    []string `json:"tags"`
    Source  string   `json:"source"`
}

func NewEnricher(geoipPath string) (*Enricher, error) {
    db, err := geoip2.Open(geoipPath)
    if err != nil {
        return nil, err
    }
    
    enricher := &Enricher{
        geoipDB:   db,
        cache:     cache.New(1*time.Hour, 2*time.Hour),
        client:    &http.Client{Timeout: 10 * time.Second},
        torExits:  make(map[string]bool),
        vpnRanges: make(map[string]bool),
    }
    
    // Load Tor exit nodes and VPN ranges
    go enricher.updateTorExits()
    go enricher.updateVPNRanges()
    
    return enricher, nil
}

func (e *Enricher) EnrichIP(ctx context.Context, ip string) (*EnrichmentData, error) {
    // Check cache first
    if cached, found := e.cache.Get(ip); found {
        return cached.(*EnrichmentData), nil
    }
    
    data := &EnrichmentData{IP: ip}
    
    // GeoIP lookup
    parsedIP := net.ParseIP(ip)
    if parsedIP != nil {
        if record, err := e.geoipDB.City(parsedIP); err == nil {
            data.Country = record.Country.IsoCode
        }
        
        if asnRecord, err := e.geoipDB.ASN(parsedIP); err == nil {
            data.ASN = int(asnRecord.AutonomousSystemNumber)
            data.ISP = asnRecord.AutonomousSystemOrganization
        }
    }
    
    // Check Tor/VPN/Cloud
    data.IsTor = e.torExits[ip]
    data.IsVPN = e.isVPN(ip)
    data.IsCloud = e.isCloudProvider(data.ISP)
    
    // Cache result
    e.cache.Set(ip, data, cache.DefaultExpiration)
    
    return data, nil
}

func (e *Enricher) EnrichAddress(ctx context.Context, address string) (*AddressTags, error) {
    // Check cache
    cacheKey := "addr:" + address
    if cached, found := e.cache.Get(cacheKey); found {
        return cached.(*AddressTags), nil
    }
    
    tags := &AddressTags{
        Address: address,
        Tags:    []string{},
    }
    
    // Check Etherscan labels
    if ethTags, err := e.getEtherscanLabels(address); err == nil {
        tags.Tags = append(tags.Tags, ethTags...)
        tags.Source = "etherscan"
    }
    
    // Check known exchange/mixer addresses
    if serviceTags := e.getServiceTags(address); len(serviceTags) > 0 {
        tags.Tags = append(tags.Tags, serviceTags...)
    }
    
    // Cache result
    e.cache.Set(cacheKey, tags, 24*time.Hour)
    
    return tags, nil
}

func (e *Enricher) updateTorExits() {
    ticker := time.NewTicker(1 * time.Hour)
    defer ticker.Stop()
    
    for {
        resp, err := e.client.Get("https://check.torproject.org/torbulkexitlist")
        if err != nil {
            time.Sleep(5 * time.Minute)
            continue
        }
        
        var exits []string
        if err := json.NewDecoder(resp.Body).Decode(&exits); err == nil {
            newTorExits := make(map[string]bool)
            for _, ip := range exits {
                newTorExits[ip] = true
            }
            e.torExits = newTorExits
        }
        resp.Body.Close()
        
        <-ticker.C
    }
}

func (e *Enricher) updateVPNRanges() {
    // Load VPN IP ranges from various sources
    vpnProviders := []string{
        "https://raw.githubusercontent.com/X4BNet/lists_vpn/main/output/vpn/ipv4.txt",
    }
    
    ticker := time.NewTicker(6 * time.Hour)
    defer ticker.Stop()
    
    for {
        newVPNRanges := make(map[string]bool)
        
        for _, url := range vpnProviders {
            resp, err := e.client.Get(url)
            if err != nil {
                continue
            }
            
            // Parse IP ranges (simplified)
            var ranges []string
            if err := json.NewDecoder(resp.Body).Decode(&ranges); err == nil {
                for _, ipRange := range ranges {
                    newVPNRanges[ipRange] = true
                }
            }
            resp.Body.Close()
        }
        
        e.vpnRanges = newVPNRanges
        <-ticker.C
    }
}

func (e *Enricher) isVPN(ip string) bool {
    // Check against VPN IP ranges
    for vpnRange := range e.vpnRanges {
        if strings.Contains(vpnRange, ip) {
            return true
        }
    }
    return false
}

func (e *Enricher) isCloudProvider(isp string) bool {
    cloudProviders := []string{
        "Amazon", "Google", "Microsoft", "DigitalOcean", 
        "Vultr", "Linode", "Hetzner", "OVH",
    }
    
    ispLower := strings.ToLower(isp)
    for _, provider := range cloudProviders {
        if strings.Contains(ispLower, strings.ToLower(provider)) {
            return true
        }
    }
    return false
}

func (e *Enricher) getEtherscanLabels(address string) ([]string, error) {
    // Simplified - would use actual Etherscan API
    knownLabels := map[string][]string{
        "0xa0b86a33e6ba3b1c4e6b0b4b6b0b4b6b0b4b6b0b": {"binance", "exchange"},
        "0xd8da6bf26964af9d7eed9e03e53415d37aa96045": {"vitalik", "ethereum_founder"},
    }
    
    if labels, exists := knownLabels[strings.ToLower(address)]; exists {
        return labels, nil
    }
    
    return []string{}, nil
}

func (e *Enricher) getServiceTags(address string) []string {
    // Local database of known services
    services := map[string][]string{
        "tornado_cash": {"mixer", "privacy", "high_risk"},
        "uniswap":      {"dex", "defi"},
        "compound":     {"lending", "defi"},
    }
    
    // This would be a proper database lookup in production
    for service, tags := range services {
        if strings.Contains(address, service) {
            return tags
        }
    }
    
    return []string{}
}