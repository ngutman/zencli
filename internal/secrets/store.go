package secrets

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/99designs/keyring"
	"golang.org/x/term"

	"github.com/ngutman/zencli/internal/config"
)

const serviceName = "zencli"

func open() (keyring.Keyring, error) {
	dir, err := config.ConfigDir()
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(filepath.Join(dir, "keyring"), 0o700); err != nil {
		return nil, err
	}
	return keyring.Open(keyring.Config{
		ServiceName:      serviceName,
		FileDir:          filepath.Join(dir, "keyring"),
		FilePasswordFunc: filePassword,
	})
}

func filePassword(_ string) (string, error) {
	if pw := os.Getenv("ZEN_KEYRING_PASSWORD"); pw != "" {
		return pw, nil
	}
	if !term.IsTerminal(int(os.Stdin.Fd())) {
		return "", errors.New("ZEN_KEYRING_PASSWORD is required for file-based keyring in non-interactive mode")
	}
	_, _ = fmt.Fprint(os.Stderr, "Keyring password: ")
	pw, err := term.ReadPassword(int(os.Stdin.Fd()))
	_, _ = fmt.Fprintln(os.Stderr)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(pw)), nil
}

func SetSecret(key, value string) error {
	kr, err := open()
	if err != nil {
		return err
	}
	return kr.Set(keyring.Item{Key: key, Data: []byte(value)})
}

func GetSecret(key string) (string, error) {
	kr, err := open()
	if err != nil {
		return "", err
	}
	item, err := kr.Get(key)
	if err != nil {
		return "", err
	}
	return string(item.Data), nil
}

func DeleteSecret(key string) error {
	kr, err := open()
	if err != nil {
		return err
	}
	err = kr.Remove(key)
	if errors.Is(err, keyring.ErrKeyNotFound) {
		return nil
	}
	return err
}
