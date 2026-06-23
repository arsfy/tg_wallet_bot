package store

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

type User struct {
	ID          int64
	TGID        int64
	DisplayName string
	Balance     int64
	CreatedAt   time.Time
}

type Transaction struct {
	ID           int64
	UserID       int64
	Amount       int64
	Reason       string
	CreatedAt    time.Time
	OperatorTGID int64
}

type Store struct {
	db *sql.DB
}

func Open(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func (s *Store) Close() error {
	return s.db.Close()
}

func (s *Store) migrate() error {
	_, err := s.db.Exec(`
CREATE TABLE IF NOT EXISTS users (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  tg_id INTEGER NOT NULL UNIQUE,
  display_name TEXT NOT NULL DEFAULT '',
  balance INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS transactions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id),
  amount INTEGER NOT NULL,
  reason TEXT NOT NULL,
  created_at TEXT NOT NULL,
  operator_tg_id INTEGER NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_transactions_user_created ON transactions(user_id, created_at DESC);
`)
	return err
}

func (s *Store) BindUser(ctx context.Context, tgID int64, displayName string) (*User, error) {
	now := time.Now().UTC().Format(time.RFC3339)
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO users (tg_id, display_name, balance, created_at) VALUES (?, ?, 0, ?)
		 ON CONFLICT(tg_id) DO UPDATE SET display_name = excluded.display_name`,
		tgID, displayName, now)
	if err != nil {
		return nil, err
	}
	id, _ := res.LastInsertId()
	if id == 0 {
		u, err := s.UserByTGID(ctx, tgID)
		if err != nil {
			return nil, err
		}
		return u, nil
	}
	return s.userByID(ctx, id)
}

func (s *Store) UserByTGID(ctx context.Context, tgID int64) (*User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, tg_id, display_name, balance, created_at FROM users WHERE tg_id = ?`, tgID)
	return scanUser(row)
}

func (s *Store) ResolveUser(ctx context.Context, key string) (*User, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, fmt.Errorf("user not found")
	}
	if id, err := strconv.ParseInt(key, 10, 64); err == nil {
		u, err := s.UserByTGID(ctx, id)
		if err != nil {
			if err == sql.ErrNoRows {
				return nil, fmt.Errorf("user not bound")
			}
			return nil, err
		}
		return u, nil
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, tg_id, display_name, balance, created_at FROM users
		 WHERE display_name != '' AND lower(display_name) = lower(?)`, key)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var users []User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		users = append(users, *u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	switch len(users) {
	case 0:
		return nil, fmt.Errorf("user not found")
	case 1:
		return &users[0], nil
	default:
		return nil, fmt.Errorf("ambiguous name, use tg_id")
	}
}

func (s *Store) ListUsers(ctx context.Context) ([]User, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, tg_id, display_name, balance, created_at FROM users ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []User
	for rows.Next() {
		u, err := scanUserRow(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *u)
	}
	return out, rows.Err()
}

func (s *Store) AdjustBalance(ctx context.Context, userTGID, operatorTGID, amount int64, reason string, at time.Time) (*User, *Transaction, error) {
	if reason == "" {
		return nil, nil, fmt.Errorf("reason is required")
	}
	if amount == 0 {
		return nil, nil, fmt.Errorf("amount must not be zero")
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback()

	var userID int64
	var balance int64
	err = tx.QueryRowContext(ctx, `SELECT id, balance FROM users WHERE tg_id = ?`, userTGID).Scan(&userID, &balance)
	if err == sql.ErrNoRows {
		return nil, nil, fmt.Errorf("user not bound")
	}
	if err != nil {
		return nil, nil, err
	}

	newBalance := balance + amount
	if newBalance < 0 {
		return nil, nil, fmt.Errorf("insufficient balance")
	}

	created := at.In(time.Local).Format(time.RFC3339)
	_, err = tx.ExecContext(ctx, `UPDATE users SET balance = ? WHERE id = ?`, newBalance, userID)
	if err != nil {
		return nil, nil, err
	}

	res, err := tx.ExecContext(ctx,
		`INSERT INTO transactions (user_id, amount, reason, created_at, operator_tg_id) VALUES (?, ?, ?, ?, ?)`,
		userID, amount, reason, created, operatorTGID)
	if err != nil {
		return nil, nil, err
	}
	tid, _ := res.LastInsertId()

	if err := tx.Commit(); err != nil {
		return nil, nil, err
	}

	u, err := s.userByID(ctx, userID)
	if err != nil {
		return nil, nil, err
	}
	t := &Transaction{
		ID:           tid,
		UserID:       userID,
		Amount:       amount,
		Reason:       reason,
		CreatedAt:    at.In(time.Local),
		OperatorTGID: operatorTGID,
	}
	return u, t, nil
}

func (s *Store) UserTransactions(ctx context.Context, userTGID int64, limit int) ([]Transaction, error) {
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	u, err := s.UserByTGID(ctx, userTGID)
	if err != nil {
		return nil, err
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, user_id, amount, reason, created_at, operator_tg_id
		 FROM transactions WHERE user_id = ? ORDER BY created_at DESC LIMIT ?`,
		u.ID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Transaction
	for rows.Next() {
		var t Transaction
		var created string
		if err := rows.Scan(&t.ID, &t.UserID, &t.Amount, &t.Reason, &created, &t.OperatorTGID); err != nil {
			return nil, err
		}
		t.CreatedAt, _ = time.Parse(time.RFC3339, created)
		out = append(out, t)
	}
	return out, rows.Err()
}

func (s *Store) userByID(ctx context.Context, id int64) (*User, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT id, tg_id, display_name, balance, created_at FROM users WHERE id = ?`, id)
	return scanUser(row)
}

func scanUser(row *sql.Row) (*User, error) {
	var u User
	var created string
	if err := row.Scan(&u.ID, &u.TGID, &u.DisplayName, &u.Balance, &created); err != nil {
		return nil, err
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return &u, nil
}

func scanUserRow(rows *sql.Rows) (*User, error) {
	var u User
	var created string
	if err := rows.Scan(&u.ID, &u.TGID, &u.DisplayName, &u.Balance, &created); err != nil {
		return nil, err
	}
	u.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return &u, nil
}