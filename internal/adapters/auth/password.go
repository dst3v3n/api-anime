package auth

import (
	"fmt"

	"github.com/alexedwards/argon2id"
	"github.com/dst3v3n/api-anime/internal/domain/apperrors"
	"github.com/dst3v3n/api-anime/internal/ports"
)

const (
	maxMemory     = 256 * 1024
	maxIterations = 10
	minSaltLength = 8
	minKeyLength  = 16
)

type Password struct{}

func New() ports.PasswordHasher {
	return &Password{}
}

func (pass *Password) Hash(password string) (string, error) {
	const op = "Hash"

	params := &argon2id.Params{
		Memory:      64 * 1024, // RAM por cálculo en KiB (64 MiB); frena ataques con GPU
		Iterations:  3,         // pasadas sobre la memoria; más pasadas, más lento
		Parallelism: 4,         // hilos que se reparten el trabajo
		SaltLength:  16,        // bytes aleatorios para que cada hash sea distinto
		KeyLength:   32,        // tamaño del hash resultante, en bytes
	}

	hash, err := argon2id.CreateHash(password, params)
	if err != nil {
		return "", apperrors.Wrap("auth", op, err)
	}

	return hash, nil
}

func (pass *Password) Verify(password, encodedHash string) (bool, error) {
	const op = "Verify"

	if err := checkHash(encodedHash); err != nil {
		cause := fmt.Errorf("%w: %w", apperrors.ErrInvalidHash, err)
		return false, apperrors.E("auth", op, apperrors.KindExternal, cause)
	}

	match, err := argon2id.ComparePasswordAndHash(password, encodedHash)
	if err != nil {
		return false, apperrors.Wrap("auth", op, err)
	}

	return match, nil
}

func checkHash(encodedHash string) error {
	params, _, _, err := argon2id.DecodeHash(encodedHash)
	if err != nil {
		return err
	}

	switch {
	case params.Memory > maxMemory,
		params.Iterations < 1 || params.Iterations > maxIterations,
		params.Parallelism < 1,
		params.SaltLength < minSaltLength,
		params.KeyLength < minKeyLength:
		return fmt.Errorf("parámetros fuera de rango")
	}

	return nil
}
