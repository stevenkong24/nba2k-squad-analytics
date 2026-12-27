// Package published loads the encrypted read-only copy into an empty database, to start on another computer.
package published

import (
	"bytes"
	"compress/gzip"
	"crypto/aes"
	"crypto/cipher"
	"crypto/pbkdf2"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
)

// The format of frontend/src/published/bundle.ts: salt, iv and ciphertext of compressed JSON.
const (
	iterations = 2_000_000
	saltSize   = 16
	ivSize     = 12
)

// Bundle is the part of the published copy that holds source data.
type Bundle struct {
	PublishedAt string                     `json:"published_at"`
	Answers     map[string]json.RawMessage `json:"answers"` // by path, as the API gave them
	Reports     map[string]struct {
		Data json.RawMessage `json:"data"`
	} `json:"reports"`
}

// Open decrypts a published copy.
func Open(file []byte, password string) (*Bundle, error) {
	if len(file) <= saltSize+ivSize {
		return nil, errors.New("this is not a published copy")
	}
	key, err := pbkdf2.Key(sha256.New, password, file[:saltSize], iterations, 32)
	if err != nil {
		return nil, fmt.Errorf("derive key: %w", err)
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("prepare cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("prepare cipher: %w", err)
	}
	zipped, err := gcm.Open(nil, file[saltSize:saltSize+ivSize], file[saltSize+ivSize:], nil)
	if err != nil {
		return nil, errors.New("the password is wrong or the file is damaged")
	}
	reader, err := gzip.NewReader(bytes.NewReader(zipped))
	if err != nil {
		return nil, fmt.Errorf("unpack: %w", err)
	}
	var out Bundle
	if err := json.NewDecoder(reader).Decode(&out); err != nil {
		return nil, fmt.Errorf("unpack: %w", err)
	}
	return &out, nil
}

// answer decodes what the API said to a path. Every path must be there.
func answer[T any](b *Bundle, path string) (out T, raw json.RawMessage, err error) {
	raw, ok := b.Answers[path]
	if !ok {
		return out, nil, fmt.Errorf("the copy has no %s", path)
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return out, nil, fmt.Errorf("read %s: %w", path, err)
	}
	return out, raw, nil
}

// list decodes a list and checks that it is whole.
func list[T any](b *Bundle, path string) (items []T, raw []json.RawMessage, err error) {
	page, _, err := answer[struct {
		Items []json.RawMessage `json:"items"`
		Total int               `json:"total"`
	}](b, path)
	if err != nil {
		return nil, nil, err
	}
	if len(page.Items) != page.Total {
		return nil, nil, fmt.Errorf("%s has %d of %d items", path, len(page.Items), page.Total)
	}
	items = make([]T, len(page.Items))
	for i, r := range page.Items {
		if err := json.Unmarshal(r, &items[i]); err != nil {
			return nil, nil, fmt.Errorf("read %s: %w", path, err)
		}
	}
	return items, page.Items, nil
}
