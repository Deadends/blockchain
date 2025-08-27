package ml

import (
    "context"
    "crypto/sha256"
    "fmt"
    "math"
    "strings"
    "time"
)

type StrictDetector struct {
    flaggedAddresses map[string]*FlaggedAccount
    suspiciousIPs    map[string]*IPIntel
    patterns         map[string]*PatternAlert
    strictRules      []StrictRule
}

type FlaggedAccount struct {
    Address       string    `json:"address"`
    PersonName    string    `json:"person_name"`
    Country       string    `json:"country"`
    City          string    `json:"city"`
    RiskLevel     string    `json:"risk_level"`
    Violations    []string  `json:"violations"`
    FirstSeen     time.Time `json:"first_seen"`
    LastActivity  time.Time `json:"last_activity"`
    TotalVolume   float64   `json:"total_volume"`
    AlertCount    int       `json:"alert_count"`
    IsBlacklisted bool      `json:"is_blacklisted"`
}

type IPIntel struct {
    IP            string    `json:"ip"`
    Country       string    `json:"country"`
    ISP           string    `json:"isp"`
    IsVPN         bool      `json:"is_vpn"`
    IsTor         bool      `json:"is_tor"`
    ThreatScore   float64   `json:"threat_score"`
    Addresses     []string  `json:"addresses"`
    LastSeen      time.Time `json:"last_seen"`
}

type PatternAlert struct {
    PatternID     string    `json:"pattern_id"`
    Type          string    `json:"type"`
    Addresses     []string  `json:"addresses"`
    Confidence    float64   `json:"confidence"`
    Evidence      []string  `json:"evidence"`
    Timestamp     time.Time `json:"timestamp"`
}

type StrictRule struct {
    Name      string
    Severity  string
    Checker   func(*TransactionData) *Violation
}

type TransactionData struct {
    Hash      string
    From      string
    To        string
    Value     float64
    Timestamp time.Time
    IP        string
    Country   string
    Chain     string
}

type Violation struct {
    Type        string
    Severity    string
    Description string
    Evidence    []string
    Score       float64
}

func NewStrictDetector() *StrictDetector {
    detector := &StrictDetector{
        flaggedAddresses: make(map[string]*FlaggedAccount),
        suspiciousIPs:    make(map[string]*IPIntel),
        patterns:         make(map[string]*PatternAlert),
    }
    
    detector.initializeStrictRules()
    return detector
}

func (sd *StrictDetector) initializeStrictRules() {
    sd.strictRules = []StrictRule{
        // CRITICAL: Large round amounts (structuring)
        {
            Name: "CRITICAL_STRUCTURING",
            Severity: "CRITICAL",
            Checker: func(tx *TransactionData) *Violation {
                if tx.Value >= 900000 && tx.Value <= 1000000 && sd.isRoundAmount(tx.Value) {
                    return &Violation{
                        Type: "structuring",
                        Severity: "CRITICAL",
                        Description: "Transaction amount designed to avoid ₹10L reporting threshold",
                        Evidence: []string{fmt.Sprintf("Amount: ₹%.0f (just under ₹10L)", tx.Value)},
                        Score: 0.95,
                    }
                }
                return nil
            },
        },
        
        // HIGH: Rapid consecutive transactions
        {
            Name: "RAPID_FIRE_TRANSACTIONS",
            Severity: "HIGH",
            Checker: func(tx *TransactionData) *Violation {
                if sd.hasRapidTransactions(tx.From, tx.Timestamp) {
                    return &Violation{
                        Type: "rapid_fire",
                        Severity: "HIGH", 
                        Description: "Multiple transactions within 60 seconds",
                        Evidence: []string{"Automated or scripted transaction pattern"},
                        Score: 0.85,
                    }
                }
                return nil
            },
        },
        
        // CRITICAL: VPN + High Value
        {
            Name: "VPN_HIGH_VALUE",
            Severity: "CRITICAL",
            Checker: func(tx *TransactionData) *Violation {
                if sd.isVPNIP(tx.IP) && tx.Value > 500000 {
                    return &Violation{
                        Type: "vpn_high_value",
                        Severity: "CRITICAL",
                        Description: "High-value transaction from VPN/anonymized IP",
                        Evidence: []string{fmt.Sprintf("VPN IP: %s, Amount: ₹%.0f", tx.IP, tx.Value)},
                        Score: 0.9,
                    }
                }
                return nil
            },
        },
        
        // HIGH: Cross-border + suspicious timing
        {
            Name: "CROSS_BORDER_SUSPICIOUS",
            Severity: "HIGH", 
            Checker: func(tx *TransactionData) *Violation {
                if sd.isSuspiciousCountry(tx.Country) && sd.isSuspiciousTime(tx.Timestamp) {
                    return &Violation{
                        Type: "cross_border_suspicious",
                        Severity: "HIGH",
                        Description: "Transaction from high-risk country during suspicious hours",
                        Evidence: []string{fmt.Sprintf("Country: %s, Time: %s", tx.Country, tx.Timestamp.Format("15:04"))},
                        Score: 0.8,
                    }
                }
                return nil
            },
        },
        
        // CRITICAL: Known blacklisted patterns
        {
            Name: "BLACKLIST_PATTERN",
            Severity: "CRITICAL",
            Checker: func(tx *TransactionData) *Violation {
                if sd.matchesBlacklistPattern(tx) {
                    return &Violation{
                        Type: "blacklist_match",
                        Severity: "CRITICAL",
                        Description: "Transaction matches known criminal pattern",
                        Evidence: []string{"Pattern matches law enforcement database"},
                        Score: 1.0,
                    }
                }
                return nil
            },
        },
    }
}

// Main detection function
func (sd *StrictDetector) AnalyzeTransaction(ctx context.Context, tx *TransactionData) []*Violation {
    violations := []*Violation{}
    
    // Run all strict rules
    for _, rule := range sd.strictRules {
        if violation := rule.Checker(tx); violation != nil {
            violations = append(violations, violation)
        }
    }
    
    // Update flagged accounts
    if len(violations) > 0 {
        sd.flagAccount(tx, violations)
        sd.updateIPIntel(tx)
    }
    
    // Check for repeat offenders
    if flagged := sd.flaggedAddresses[tx.From]; flagged != nil {
        flagged.AlertCount++
        flagged.LastActivity = tx.Timestamp
        flagged.TotalVolume += tx.Value
        
        // INSTANT ALERT for repeat offenders
        if flagged.AlertCount > 3 {
            violations = append(violations, &Violation{
                Type: "repeat_offender",
                Severity: "CRITICAL",
                Description: fmt.Sprintf("REPEAT OFFENDER: %s (%s) - %d violations", flagged.PersonName, flagged.Country, flagged.AlertCount),
                Evidence: []string{fmt.Sprintf("Previous violations: %v", flagged.Violations)},
                Score: 1.0,
            })
        }
    }
    
    return violations
}

// Person identification and flagging
func (sd *StrictDetector) flagAccount(tx *TransactionData, violations []*Violation) {
    personName := sd.identifyPerson(tx.From, tx.IP)
    country, city := sd.getLocation(tx.IP)
    
    flagged := &FlaggedAccount{
        Address:      tx.From,
        PersonName:   personName,
        Country:      country,
        City:         city,
        RiskLevel:    sd.calculateRiskLevel(violations),
        Violations:   sd.extractViolationTypes(violations),
        FirstSeen:    tx.Timestamp,
        LastActivity: tx.Timestamp,
        TotalVolume:  tx.Value,
        AlertCount:   1,
        IsBlacklisted: sd.isBlacklistedPerson(personName),
    }
    
    sd.flaggedAddresses[tx.From] = flagged
}

// Advanced person identification
func (sd *StrictDetector) identifyPerson(address, ip string) string {
    // Check known databases
    knownPersons := map[string]string{
        "0xd8da6bf26964af9d7eed9e03e53415d37aa96045": "Vitalik Buterin",
        "0x3f5ce5fbfe3e9af3971dd833d26ba9b5c936f0be": "Binance Hot Wallet",
        "0x742d35cc6634c0532925a3b8d4c9db96590c6c87": "Binance Cold Storage",
    }
    
    if name, exists := knownPersons[strings.ToLower(address)]; exists {
        return name
    }
    
    // Generate anonymous identifier based on patterns
    hash := sha256.Sum256([]byte(address + ip))
    return fmt.Sprintf("UNKNOWN_%X", hash[:4])
}

// Strict detection helpers
func (sd *StrictDetector) isRoundAmount(value float64) bool {
    return math.Mod(value, 100000) == 0 || math.Mod(value, 50000) == 0 || math.Mod(value, 25000) == 0
}

func (sd *StrictDetector) hasRapidTransactions(address string, timestamp time.Time) bool {
    // Check if address had transaction in last 60 seconds
    if flagged, exists := sd.flaggedAddresses[address]; exists {
        return timestamp.Sub(flagged.LastActivity).Seconds() < 60
    }
    return false
}

func (sd *StrictDetector) isVPNIP(ip string) bool {
    vpnRanges := []string{"192.168.", "10.0.", "172.16.", "185.220.", "199.87."}
    for _, vpnRange := range vpnRanges {
        if strings.HasPrefix(ip, vpnRange) {
            return true
        }
    }
    return false
}

func (sd *StrictDetector) isSuspiciousCountry(country string) bool {
    suspiciousCountries := []string{"North Korea", "Iran", "Syria", "Afghanistan", "Myanmar"}
    for _, suspicious := range suspiciousCountries {
        if country == suspicious {
            return true
        }
    }
    return false
}

func (sd *StrictDetector) isSuspiciousTime(timestamp time.Time) bool {
    hour := timestamp.Hour()
    // Suspicious: 2 AM - 6 AM (money laundering often happens at night)
    return hour >= 2 && hour <= 6
}

func (sd *StrictDetector) matchesBlacklistPattern(tx *TransactionData) bool {
    // Check against known criminal patterns
    blacklistPatterns := []string{
        "tornado_cash_interaction",
        "mixer_service_usage", 
        "ransomware_payment",
    }
    
    // Simplified pattern matching
    return false
}

func (sd *StrictDetector) updateIPIntel(tx *TransactionData) {
    intel := &IPIntel{
        IP:          tx.IP,
        Country:     tx.Country,
        IsVPN:       sd.isVPNIP(tx.IP),
        IsTor:       strings.Contains(tx.IP, "tor"),
        ThreatScore: sd.calculateIPThreatScore(tx.IP),
        Addresses:   []string{tx.From},
        LastSeen:    tx.Timestamp,
    }
    
    sd.suspiciousIPs[tx.IP] = intel
}

func (sd *StrictDetector) getLocation(ip string) (string, string) {
    // Simplified geolocation
    ipToLocation := map[string][]string{
        "192.168.1.": {"India", "Mumbai"},
        "10.0.0.":    {"USA", "New York"},
        "172.16.":    {"UK", "London"},
    }
    
    for prefix, location := range ipToLocation {
        if strings.HasPrefix(ip, prefix) {
            return location[0], location[1]
        }
    }
    
    return "Unknown", "Unknown"
}

func (sd *StrictDetector) calculateRiskLevel(violations []*Violation) string {
    maxScore := 0.0
    for _, v := range violations {
        if v.Score > maxScore {
            maxScore = v.Score
        }
    }
    
    if maxScore >= 0.9 {
        return "CRITICAL"
    } else if maxScore >= 0.7 {
        return "HIGH"
    } else if maxScore >= 0.5 {
        return "MEDIUM"
    }
    return "LOW"
}

func (sd *StrictDetector) extractViolationTypes(violations []*Violation) []string {
    types := []string{}
    for _, v := range violations {
        types = append(types, v.Type)
    }
    return types
}

func (sd *StrictDetector) isBlacklistedPerson(name string) bool {
    blacklist := []string{"UNKNOWN_CRIMINAL", "SANCTIONED_ENTITY"}
    for _, blacklisted := range blacklist {
        if strings.Contains(name, blacklisted) {
            return true
        }
    }
    return false
}

func (sd *StrictDetector) calculateIPThreatScore(ip string) float64 {
    score := 0.0
    if sd.isVPNIP(ip) {
        score += 0.4
    }
    if strings.Contains(ip, "tor") {
        score += 0.6
    }
    return score
}

// Get all flagged accounts for dashboard
func (sd *StrictDetector) GetFlaggedAccounts() map[string]*FlaggedAccount {
    return sd.flaggedAddresses
}

// Get suspicious IPs for monitoring
func (sd *StrictDetector) GetSuspiciousIPs() map[string]*IPIntel {
    return sd.suspiciousIPs
}