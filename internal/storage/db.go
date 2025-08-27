package storage

import (
    "context"
    "database/sql"
    "github.com/uptrace/bun"
    "github.com/uptrace/bun/dialect/pgdialect"
    "github.com/uptrace/bun/driver/pgdriver"
    "github.com/uptrace/bun/extra/bundebug"
)

type DB struct {
    *bun.DB
}

func NewDB(dsn string) (*DB, error) {
    sqldb := sql.OpenDB(pgdriver.NewConnector(pgdriver.WithDSN(dsn)))
    db := bun.NewDB(sqldb, pgdialect.New())
    db.AddQueryHook(bundebug.NewQueryHook(bundebug.WithVerbose(true)))
    
    return &DB{DB: db}, nil
}

func (db *DB) CreateTables(ctx context.Context) error {
    models := []interface{}{
        (*Transaction)(nil),
        (*Wallet)(nil),
        (*Edge)(nil),
        (*IPSighting)(nil),
        (*Alert)(nil),
    }
    
    for _, model := range models {
        if _, err := db.NewCreateTable().Model(model).IfNotExists().Exec(ctx); err != nil {
            return err
        }
    }
    
    return nil
}

func (db *DB) InsertTransaction(ctx context.Context, tx *Transaction) error {
    _, err := db.NewInsert().Model(tx).On("CONFLICT (hash) DO NOTHING").Exec(ctx)
    return err
}

func (db *DB) GetRecentTransactions(ctx context.Context, limit int) ([]*Transaction, error) {
    var txs []*Transaction
    err := db.NewSelect().Model(&txs).Order("first_seen_ts DESC").Limit(limit).Scan(ctx)
    return txs, err
}

func (db *DB) InsertAlert(ctx context.Context, alert *Alert) error {
    _, err := db.NewInsert().Model(alert).Exec(ctx)
    return err
}

func (db *DB) GetWalletsByTag(ctx context.Context, tag string) ([]*Wallet, error) {
    var wallets []*Wallet
    err := db.NewSelect().Model(&wallets).Where("? = ANY(tags)", tag).Scan(ctx)
    return wallets, err
}