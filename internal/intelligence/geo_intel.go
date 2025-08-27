package intelligence

import (
    "context"
    "net"
    "net/http"
    "strings"
    "time"
    
    "github.com/oschwald/geoip2-golang"
)

type GeoIntelligence struct {
    geoipDB    *geoip2.Reader
    client     *http.Client
    ipCache    map[string]*LocationData
}

type LocationData struct {
    Country     string  `json:"country"`
    City        string  `json:"city"`
    Latitude    float64 `json:"latitude"`
    Longitude   float64 `json:"longitude"`
    ISP         string  `json:"isp"`
    IsVPN       bool    `json:"is_vpn"`
    IsTor       bool    `json:"is_tor"`
    RiskScore   float64 `json:"risk_score"`
}

type PersonIntel struct {
    WalletAddress string   `json:"wallet_address"`
    KnownNames    []string `json:"known_names"`
    RiskLevel     string   `json:"risk_level"`
    Tags          []string `json:"tags"`
}

func NewGeoIntelligence(geoipPath string) (*GeoIntelligence, error) {
    db, err := geoip2.Open(geoipPath)
    if err != nil {
        return nil, err
    }
    
    return &GeoIntelligence{
        geoipDB: db,
        client:  &http.Client{Timeout: 10 * time.Second},
        ipCache: make(map[string]*LocationData),
    }, nil
}

func (gi *GeoIntelligence) AnalyzeIP(ctx context.Context, ip string) (*LocationData, error) {
    if cached, exists := gi.ipCache[ip]; exists {
        return cached, nil
    }
    
    location := &LocationData{}
    
    parsedIP := net.ParseIP(ip)
    if parsedIP != nil {
        if record, err := gi.geoipDB.City(parsedIP); err == nil {
            location.Country = record.Country.Names["en"]
            location.City = record.City.Names["en"]
            location.Latitude = record.Location.Latitude
            location.Longitude = record.Location.Longitude
        }
        
        if asnRecord, err := gi.geoipDB.ASN(parsedIP); err == nil {
            location.ISP = asnRecord.AutonomousSystemOrganization
        }
    }
    
    location.IsVPN = gi.detectVPN(ip, location.ISP)
    location.IsTor = gi.detectTor(ip)
    location.RiskScore = gi.calculateRiskScore(location)
    
    gi.ipCache[ip] = location
    return location, nil
}

func (gi *GeoIntelligence) GatherPersonIntel(ctx context.Context, walletAddress string) (*PersonIntel, error) {
    intel := &PersonIntel{
        WalletAddress: walletAddress,
        KnownNames:    gi.searchKnownNames(walletAddress),
        Tags:          gi.getWalletTags(walletAddress),
    }
    
    intel.RiskLevel = gi.assessPersonRisk(intel)
    return intel, nil
}

func (gi *GeoIntelligence) detectVPN(ip, isp string) bool {
    vpnKeywords := []string{"vpn", "proxy", "tunnel"}
    ispLower := strings.ToLower(isp)
    
    for _, keyword := range vpnKeywords {
        if strings.Contains(ispLower, keyword) {
            return true
        }
    }
    return false
}

func (gi *GeoIntelligence) detectTor(ip string) bool {
    torExits := []string{"192.42.116.", "199.87.154."}
    for _, prefix := range torExits {
        if strings.HasPrefix(ip, prefix) {
            return true
        }
    }
    return false
}

func (gi *GeoIntelligence) calculateRiskScore(location *LocationData) float64 {
    score := 0.0
    if location.IsVPN { score += 0.3 }
    if location.IsTor { score += 0.5 }
    return score
}

func (gi *GeoIntelligence) searchKnownNames(address string) []string {
    knownAddresses := map[string][]string{
        "0xd8da6bf26964af9d7eed9e03e53415d37aa96045": {"Vitalik Buterin"},
        "0x3f5ce5fbfe3e9af3971dd833d26ba9b5c936f0be": {"Binance Hot Wallet"},
    }
    
    if names, exists := knownAddresses[strings.ToLower(address)]; exists {
        return names
    }
    return []string{}
}

func (gi *GeoIntelligence) getWalletTags(address string) []string {
    return []string{}
}

func (gi *GeoIntelligence) assessPersonRisk(intel *PersonIntel) string {
    if len(intel.KnownNames) > 0 {
        return "low"
    }
    return "medium"
}