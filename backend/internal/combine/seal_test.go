package combine

import (
	"bytes"
	"testing"
)

func TestVault(t *testing.T) {
	t.Parallel()
	salt := bytes.Repeat([]byte{7}, saltSize)
	v, err := newVault("a long password", salt, 1000)
	if err != nil {
		t.Fatal(err)
	}
	file := v.seal("data", []byte("secret"))
	if bytes.Contains(file, []byte("secret")) || bytes.Equal(file, v.seal("data", []byte("secret"))) {
		t.Error("the file shows its content, or two files are the same")
	}
	if plain, err := v.open("data", file); err != nil || string(plain) != "secret" {
		t.Errorf("got %q, %v", plain, err)
	}
	other, err := newVault("another password", salt, 1000)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := other.open("data", file); err == nil {
		t.Error("a wrong password opened the file")
	}
	if _, err := v.open("screenshots/x", file); err == nil {
		t.Error("a file opened under another name")
	}
	file[len(file)-1] ^= 1
	if _, err := v.open("data", file); err == nil {
		t.Error("a damaged file opened")
	}
	if _, err := v.open("data", nil); err == nil {
		t.Error("an empty file opened")
	}
}
