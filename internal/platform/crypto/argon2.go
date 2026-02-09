package crypto

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2idConfig holds the parameters for Argon2id hashing.
type Argon2idConfig struct {
	Memory      uint32 // Memory in KiB
	Iterations  uint32 // Number of iterations
	Parallelism uint8  // Degree of parallelism
	SaltLength  uint32 // Length of salt in bytes
	KeyLength   uint32 // Length of derived key in bytes
}

// DefaultArgon2idConfig returns recommended parameters for Argon2id.
// These parameters provide a good balance between security and performance.
func DefaultArgon2idConfig() Argon2idConfig {
	return Argon2idConfig{
		Memory:      64 * 1024, // 64 MiB
		Iterations:  1,
		Parallelism: 4,
		SaltLength:  16,
		KeyLength:   32,
	}
}

// LightArgon2idConfig returns lighter parameters for less sensitive data.
// Use this for identity hashing where verification is infrequent.
func LightArgon2idConfig() Argon2idConfig {
	return Argon2idConfig{
		Memory:      32 * 1024, // 32 MiB
		Iterations:  1,
		Parallelism: 2,
		SaltLength:  16,
		KeyLength:   32,
	}
}

// HashArgon2id hashes the input using Argon2id with the given configuration.
// Returns a string in the format: $argon2id$v=19$m=<memory>,t=<iterations>,p=<parallelism>$<salt>$<hash>
func HashArgon2id(input string, cfg Argon2idConfig) (string, error) {
	// Generate random salt
	salt := make([]byte, cfg.SaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}

	// Derive key using Argon2id
	hash := argon2.IDKey(
		[]byte(input),
		salt,
		cfg.Iterations,
		cfg.Memory,
		cfg.Parallelism,
		cfg.KeyLength,
	)

	// Encode to base64
	saltB64 := base64.RawStdEncoding.EncodeToString(salt)
	hashB64 := base64.RawStdEncoding.EncodeToString(hash)

	// Format: $argon2id$v=19$m=<memory>,t=<iterations>,p=<parallelism>$<salt>$<hash>
	encoded := fmt.Sprintf(
		"$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version,
		cfg.Memory,
		cfg.Iterations,
		cfg.Parallelism,
		saltB64,
		hashB64,
	)

	return encoded, nil
}

// VerifyArgon2id verifies an input against an Argon2id hash.
func VerifyArgon2id(input, encoded string) (bool, error) {
	// Parse the encoded hash
	cfg, salt, hash, err := parseArgon2idHash(encoded)
	if err != nil {
		return false, err
	}

	// Derive key from input using same parameters
	otherHash := argon2.IDKey(
		[]byte(input),
		salt,
		cfg.Iterations,
		cfg.Memory,
		cfg.Parallelism,
		cfg.KeyLength,
	)

	// Compare using constant-time comparison
	return subtle.ConstantTimeCompare(hash, otherHash) == 1, nil
}

// parseArgon2idHash parses an encoded Argon2id hash string.
func parseArgon2idHash(encoded string) (cfg Argon2idConfig, salt, hash []byte, err error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 {
		return cfg, nil, nil, fmt.Errorf("invalid hash format: expected 6 parts, got %d", len(parts))
	}

	if parts[1] != "argon2id" {
		return cfg, nil, nil, fmt.Errorf("invalid hash type: expected argon2id, got %s", parts[1])
	}

	var version int
	_, err = fmt.Sscanf(parts[2], "v=%d", &version)
	if err != nil {
		return cfg, nil, nil, fmt.Errorf("parse version: %w", err)
	}
	if version != argon2.Version {
		return cfg, nil, nil, fmt.Errorf("incompatible version: expected %d, got %d", argon2.Version, version)
	}

	_, err = fmt.Sscanf(parts[3], "m=%d,t=%d,p=%d", &cfg.Memory, &cfg.Iterations, &cfg.Parallelism)
	if err != nil {
		return cfg, nil, nil, fmt.Errorf("parse parameters: %w", err)
	}

	salt, err = base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil {
		return cfg, nil, nil, fmt.Errorf("decode salt: %w", err)
	}

	hash, err = base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil {
		return cfg, nil, nil, fmt.Errorf("decode hash: %w", err)
	}

	cfg.SaltLength = uint32(len(salt))
	cfg.KeyLength = uint32(len(hash))

	return cfg, salt, hash, nil
}

// HashIdentity is a convenience function for hashing identity documents (BVN, NIN, RC).
// Uses lighter parameters since identity verification is infrequent.
func HashIdentity(value string) (string, error) {
	return HashArgon2id(value, LightArgon2idConfig())
}

// VerifyIdentity is a convenience function for verifying identity document hashes.
func VerifyIdentity(value, hash string) (bool, error) {
	return VerifyArgon2id(value, hash)
}
