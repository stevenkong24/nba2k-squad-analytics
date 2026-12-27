package combine

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
)

const (
	iterations = 2_000_000
	saltSize   = 16
)

// vault encrypts every file of one repository with one key, because making a key takes about a second.
type vault struct{ aead cipher.AEAD }

func newVault(password string, salt []byte, rounds int) (vault, error) {
	if len(salt) != saltSize {
		return vault{}, errors.New("the file salt of the sync repository is damaged")
	}
	key, err := pbkdf2.Key(sha256.New, password, salt, rounds, 32)
	if err != nil {
		return vault{}, fmt.Errorf("derive key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return vault{}, fmt.Errorf("prepare cipher: %w", err)
	}
	aead, err := cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return vault{}, fmt.Errorf("prepare cipher: %w", err)
	}
	return vault{aead}, nil
}

func newSalt() []byte {
	salt := make([]byte, saltSize)
	_, _ = rand.Read(salt) // never fails
	return salt
}

// seal encrypts a file. Its name is part of the check, so nobody can put one file in the place of another.
func (v vault) seal(name string, plain []byte) []byte {
	return v.aead.Seal(nil, nil, plain, []byte(name))
}

func (v vault) open(name string, file []byte) ([]byte, error) {
	plain, err := v.aead.Open(nil, nil, file, []byte(name))
	if err != nil {
		return nil, fmt.Errorf("%s: SYNC_PASSWORD is wrong or the file is damaged", name)
	}
	return plain, nil
}
