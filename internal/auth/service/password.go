package service

import (
	"crypto/md5"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

const (
	argonMemory      = 64 * 1024
	argonIterations  = 3
	argonParallelism = 2
	argonSaltLength  = 16
	argonKeyLength   = 32
)

var ErrInvalidPasswordHash = errors.New("invalid password hash")

func HashPassword(password string) (string, error) {
	salt := make([]byte, argonSaltLength)

	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate password salt: %w", err)
	}

	hash := argon2.IDKey(
		[]byte(password),
		salt,
		argonIterations,
		argonMemory,
		argonParallelism,
		argonKeyLength,
	)

	saltEncoded := base64.RawStdEncoding.EncodeToString(salt)
	hashEncoded := base64.RawStdEncoding.EncodeToString(hash)

	return fmt.Sprintf(
		"$argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		argonMemory,
		argonIterations,
		argonParallelism,
		saltEncoded,
		hashEncoded,
	), nil
}

type passwordVerificationResult struct {
	Valid       bool
	NeedsRehash bool
}

func (s *Service) verifyUserPassword(
	password string,
	passwordHash string,
) (passwordVerificationResult, error) {
	if strings.HasPrefix(
		passwordHash,
		legacyPasswordPrefix,
	) {
		if s.legacyPasswordPepper == "" {
			return passwordVerificationResult{},
				fmt.Errorf(
					"legacy password pepper is not configured",
				)
		}

		valid := VerifyLegacyPassword(
			password,
			passwordHash,
			s.legacyPasswordPepper,
		)

		return passwordVerificationResult{
			Valid:       valid,
			NeedsRehash: valid,
		}, nil
	}

	valid, err := VerifyPassword(
		password,
		passwordHash,
	)
	if err != nil {
		return passwordVerificationResult{},
			fmt.Errorf(
				"verify password: %w",
				err,
			)
	}

	return passwordVerificationResult{
		Valid: valid,
	}, nil
}

func VerifyPassword(
	password string,
	encodedHash string,
) (bool, error) {
	parts := strings.Split(encodedHash, "$")

	if len(parts) != 6 {
		return false, ErrInvalidPasswordHash
	}

	var (
		version     int
		memory      uint32
		iterations  uint32
		parallelism uint8
	)

	if _, err := fmt.Sscanf(
		parts[2],
		"v=%d",
		&version,
	); err != nil {
		return false, ErrInvalidPasswordHash
	}

	if version != argon2.Version {
		return false, ErrInvalidPasswordHash
	}

	if _, err := fmt.Sscanf(
		parts[3],
		"m=%d,t=%d,p=%d",
		&memory,
		&iterations,
		&parallelism,
	); err != nil {
		return false, ErrInvalidPasswordHash
	}

	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	expectedHash, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return false, ErrInvalidPasswordHash
	}

	actualHash := argon2.IDKey(
		[]byte(password),
		salt,
		iterations,
		memory,
		parallelism,
		uint32(len(expectedHash)),
	)

	return subtle.ConstantTimeCompare(
		actualHash,
		expectedHash,
	) == 1, nil
}

var (
	ErrPasswordTooShort = errors.New("password is too short")
	ErrPasswordTooLong  = errors.New("password is too long")
)

func ValidatePassword(password string) error {
	const (
		minLength = 8
		maxLength = 128
	)

	length := len([]rune(password))

	if length < minLength {
		return ErrPasswordTooShort
	}

	if length > maxLength {
		return ErrPasswordTooLong
	}

	return nil
}

const legacyPasswordPrefix = "$legacy$"

func VerifyLegacyPassword(
	password string,
	passwordHash string,
	pepper string,
) bool {
	if !strings.HasPrefix(
		passwordHash,
		legacyPasswordPrefix,
	) {
		return false
	}

	expectedHash := strings.TrimPrefix(
		passwordHash,
		legacyPasswordPrefix,
	)

	hp := md5.Sum([]byte(password))
	hashedPassword := hex.EncodeToString(hp[:])

	hs := md5.Sum([]byte(pepper))
	hashedPepper := hex.EncodeToString(hs[:])

	value :=
		pepper +
			hashedPassword +
			hashedPepper +
			pepper

	hf := md5.Sum([]byte(value))
	actualHash := hex.EncodeToString(hf[:])

	return subtle.ConstantTimeCompare(
		[]byte(actualHash),
		[]byte(expectedHash),
	) == 1
}
