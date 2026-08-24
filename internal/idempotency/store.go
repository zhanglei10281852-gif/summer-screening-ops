package idempotency

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

type Store struct{ DB *sql.DB }
type Record struct {
	StatusCode int
	Response   json.RawMessage
}

func Hash(body []byte) string { sum := sha256.Sum256(body); return hex.EncodeToString(sum[:]) }
func (s Store) Get(ctx context.Context, key, requestHash string) (Record, bool, error) {
	var r Record
	var raw string
	var storedHash string
	err := s.DB.QueryRowContext(ctx, "SELECT request_hash,response_json,status_code FROM idempotency_keys WHERE key=?", key).Scan(&storedHash, &raw, &r.StatusCode)
	if errors.Is(err, sql.ErrNoRows) {
		return r, false, nil
	}
	if err != nil {
		return r, false, err
	}
	if storedHash != requestHash {
		return r, false, errors.New("idempotency key reused with different request")
	}
	r.Response = json.RawMessage(raw)
	return r, true, nil
}
func (s Store) Put(ctx context.Context, key, requestHash string, status int, response any) error {
	raw, err := json.Marshal(response)
	if err != nil {
		return err
	}
	_, err = s.DB.ExecContext(ctx, "INSERT INTO idempotency_keys(key,request_hash,response_json,status_code,created_at) VALUES(?,?,?,?,?)", key, requestHash, string(raw), status, time.Now().UTC().Format(time.RFC3339))
	return err
}

func (s Store) Reserve(ctx context.Context, key, requestHash string) error {
	_, err := s.DB.ExecContext(ctx,
		"INSERT INTO idempotency_keys(key,request_hash,response_json,status_code,created_at) VALUES(?,?,?,?,?)",
		key, requestHash, "{}", 102, time.Now().UTC().Format(time.RFC3339))
	if err == nil {
		return nil
	}
	if _, found, lookupErr := s.Get(ctx, key, requestHash); lookupErr != nil {
		return lookupErr
	} else if found {
		return fmt.Errorf("idempotency request already active: %s", key)
	}
	return err
}

func (s Store) Release(ctx context.Context, key, requestHash string) error {
	_, err := s.DB.ExecContext(ctx,
		"DELETE FROM idempotency_keys WHERE key=? AND request_hash=? AND status_code=102",
		key, requestHash)
	return err
}
