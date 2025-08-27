package detector

import (
    "context"
    "log"
    "time"
    
    "blockchain-intel/internal/storage"
)

type RuleEngine struct {
    db    *storage.DB
    rules []Rule
}

type Rule interface {
    Name() string
    Evaluate(ctx context.Context, tx *storage.Transaction) ([]*storage.Alert, error)
}

type WhaleRule struct {
    threshold float64
}

type BurstRule struct {
    windowSize time.Duration
    minAmount  float64
    minCount   int
}

type FunnelRule struct {
    windowSize   time.Duration
    minSenders   int
    minAmount    float64
}

type MixerRule struct {
    mixerTags []string
}

func NewRuleEngine(db *storage.DB) *RuleEngine {
    engine := &RuleEngine{
        db: db,
        rules: []Rule{
            &WhaleRule{threshold: 1000000}, // $1M
            &BurstRule{
                windowSize: time.Hour,
                minAmount:  2000000, // $2M
                minCount:   10,
            },
            &FunnelRule{
                windowSize: 24 * time.Hour,
                minSenders: 20,
                minAmount:  100000, // $100K
            },
            &MixerRule{
                mixerTags: []string{"mixer", "tornado_cash", "blender"},
            },
        },
    }
    return engine
}

func (re *RuleEngine) ProcessTransaction(ctx context.Context, tx *storage.Transaction) error {
    for _, rule := range re.rules {
        alerts, err := rule.Evaluate(ctx, tx)
        if err != nil {
            log.Printf("Rule %s error: %v", rule.Name(), err)
            continue
        }
        
        for _, alert := range alerts {
            if err := re.db.InsertAlert(ctx, alert); err != nil {
                log.Printf("Failed to insert alert: %v", err)
            } else {
                log.Printf("Alert: %s - Score: %.2f", alert.Kind, alert.Score)
            }
        }
    }
    return nil
}

// Whale Transaction Rule
func (wr *WhaleRule) Name() string {
    return "whale_transaction"
}

func (wr *WhaleRule) Evaluate(ctx context.Context, tx *storage.Transaction) ([]*storage.Alert, error) {
    if tx.USD >= wr.threshold {
        alert := &storage.Alert{
            Kind:  "whale_tx",
            Score: 1.0,
            Payload: map[string]interface{}{
                "tx_hash":   tx.Hash,
                "from_addr": tx.FromAddr,
                "to_addr":   tx.ToAddr,
                "usd_value": tx.USD,
                "chain":     tx.Chain,
                "severity":  "critical",
            },
        }
        return []*storage.Alert{alert}, nil
    }
    return nil, nil
}

// Burst Activity Rule
func (br *BurstRule) Name() string {
    return "burst_activity"
}

func (br *BurstRule) Evaluate(ctx context.Context, tx *storage.Transaction) ([]*storage.Alert, error) {
    // This would use the actual database connection passed from the engine
    // For now, return no alerts as this is a demo
    return nil, nil
}

// Funnel Detection Rule
func (fr *FunnelRule) Name() string {
    return "funnel_detection"
}

func (fr *FunnelRule) Evaluate(ctx context.Context, tx *storage.Transaction) ([]*storage.Alert, error) {
    // This would use the actual database connection passed from the engine
    // For now, return no alerts as this is a demo
    return nil, nil
}

// Mixer Interaction Rule
func (mr *MixerRule) Name() string {
    return "mixer_interaction"
}

func (mr *MixerRule) Evaluate(ctx context.Context, tx *storage.Transaction) ([]*storage.Alert, error) {
    // Check if transaction involves known mixer
    for _, tag := range tx.Tags {
        for _, mixerTag := range mr.mixerTags {
            if tag == mixerTag {
                severity := "high"
                if tx.USD > 100000 {
                    severity = "critical"
                }
                
                alert := &storage.Alert{
                    Kind:  "mixer_interaction",
                    Score: 0.9,
                    Payload: map[string]interface{}{
                        "tx_hash":    tx.Hash,
                        "from_addr":  tx.FromAddr,
                        "to_addr":    tx.ToAddr,
                        "mixer_tag":  tag,
                        "usd_value":  tx.USD,
                        "severity":   severity,
                        "is_vpn":     tx.IsVPN,
                    },
                }
                return []*storage.Alert{alert}, nil
            }
        }
    }
    
    return nil, nil
}

func min(a, b float64) float64 {
    if a < b {
        return a
    }
    return b
}