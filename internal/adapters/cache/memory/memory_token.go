package memory

import (
	"context"
	"sync"
	"time"

	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

type keyValue struct {
	status     string
	expiration time.Time
}

type MemoryToken struct {
	data map[string]keyValue
	mu   sync.RWMutex
}

func NewMemoryToken() ports.StorageToken {
	memory := make(map[string]keyValue)
	return &MemoryToken{
		data: memory,
	}
}

func (m *MemoryToken) ExistsToken(ctx context.Context, key string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	data, ok := m.data[key]
	if !ok {
		return false, nil
	}

	if data.expiration.IsZero() || time.Now().After(data.expiration) {
		delete(m.data, key)
		return false, nil
	}

	return true, nil
}

func (m *MemoryToken) GetToken(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	data, ok := m.data[key]
	if ok && (data.expiration.IsZero() || time.Now().After(data.expiration)) {
		delete(m.data, key)
		ok = false
	}
	if !ok {
		return "", apperrors.E("MemoryToken", "GetToken", apperrors.KindNotFound, apperrors.ErrTokenNotFound)
	}

	return data.status, nil
}

func (m *MemoryToken) SetToken(ctx context.Context, key, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	_, ok := m.data[key]
	if ok {
		return nil
	}

	expiration := time.Now().Add(24 * time.Hour)
	m.data[key] = keyValue{
		expiration: expiration,
		status:     value,
	}

	return nil
}

func (m *MemoryToken) UpdateToken(ctx context.Context, key, value string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	data, ok := m.data[key]
	if ok && (data.expiration.IsZero() || time.Now().After(data.expiration)) {
		delete(m.data, key)
		ok = false
	}
	if !ok {
		return apperrors.E("MemoryToken", "UpdateToken", apperrors.KindNotFound, apperrors.ErrTokenNotFound)
	}

	m.data[key] = keyValue{
		expiration: data.expiration,
		status:     value,
	}
	return nil
}

func (m *MemoryToken) DeleteToken(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	delete(m.data, key)
	return nil
}

func (m *MemoryToken) UseToken(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	data, ok := m.data[key]
	if ok && (data.expiration.IsZero() || time.Now().After(data.expiration)) {
		delete(m.data, key)
		ok = false
	}
	if !ok {
		return "", apperrors.E("MemoryToken", "UseToken", apperrors.KindNotFound, apperrors.ErrTokenNotFound)
	}

	previous := data.status
	data.status = "used"
	m.data[key] = data

	return previous, nil
}
