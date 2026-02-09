package postgres

import (
	"context"
	"database/sql"
	"fmt"
)

// TxOptions contains transaction options.
type TxOptions struct {
	Isolation sql.IsolationLevel
	ReadOnly  bool
}

// DefaultTxOptions returns default transaction options.
func DefaultTxOptions() *TxOptions {
	return &TxOptions{
		Isolation: sql.LevelDefault,
		ReadOnly:  false,
	}
}

// SerializableTxOptions returns transaction options for serializable isolation.
// Use this for financial transactions that require strict consistency.
func SerializableTxOptions() *TxOptions {
	return &TxOptions{
		Isolation: sql.LevelSerializable,
		ReadOnly:  false,
	}
}

// ReadOnlyTxOptions returns transaction options for read-only transactions.
func ReadOnlyTxOptions() *TxOptions {
	return &TxOptions{
		Isolation: sql.LevelRepeatableRead,
		ReadOnly:  true,
	}
}

// Tx wraps sql.Tx with additional helpers.
type Tx struct {
	*sql.Tx
}

// BeginTx starts a new transaction with the given options.
func (db *DB) BeginTx(ctx context.Context, opts *TxOptions) (*Tx, error) {
	if opts == nil {
		opts = DefaultTxOptions()
	}

	tx, err := db.DB.BeginTx(ctx, &sql.TxOptions{
		Isolation: opts.Isolation,
		ReadOnly:  opts.ReadOnly,
	})
	if err != nil {
		return nil, fmt.Errorf("begin transaction: %w", err)
	}

	return &Tx{Tx: tx}, nil
}

// WithTx executes a function within a transaction.
// The transaction is committed if the function returns nil, otherwise it's rolled back.
func (db *DB) WithTx(ctx context.Context, opts *TxOptions, fn func(*Tx) error) error {
	tx, err := db.BeginTx(ctx, opts)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
	}()

	if err := fn(tx); err != nil {
		if rbErr := tx.Rollback(); rbErr != nil {
			return fmt.Errorf("rollback failed: %v (original error: %w)", rbErr, err)
		}
		return err
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// WithSerializableTx executes a function within a serializable transaction.
// Use this for financial operations that require strict consistency.
func (db *DB) WithSerializableTx(ctx context.Context, fn func(*Tx) error) error {
	return db.WithTx(ctx, SerializableTxOptions(), fn)
}

// QueryRowContext executes a query that returns at most one row within the transaction.
func (tx *Tx) QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row {
	return tx.Tx.QueryRowContext(ctx, query, args...)
}

// QueryContext executes a query that returns rows within the transaction.
func (tx *Tx) QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	return tx.Tx.QueryContext(ctx, query, args...)
}

// ExecContext executes a query that doesn't return rows within the transaction.
func (tx *Tx) ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error) {
	return tx.Tx.ExecContext(ctx, query, args...)
}
