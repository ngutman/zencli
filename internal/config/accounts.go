package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const AppName = "zencli"

type Account struct {
	Name      string `json:"name"`
	Subdomain string `json:"subdomain"`
	Email     string `json:"email,omitempty"`
	AuthType  string `json:"auth_type"`
	BaseURL   string `json:"base_url"`
}

type AccountsFile struct {
	Default  string             `json:"default,omitempty"`
	Accounts map[string]Account `json:"accounts,omitempty"`
}

func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, AppName), nil
}

func AccountsPath() (string, error) {
	dir, err := ConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "accounts.json"), nil
}

func LoadAccounts() (*AccountsFile, error) {
	path, err := AccountsPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return &AccountsFile{Accounts: map[string]Account{}}, nil
		}
		return nil, err
	}
	var cfg AccountsFile
	if len(strings.TrimSpace(string(data))) == 0 {
		cfg.Accounts = map[string]Account{}
		return &cfg, nil
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse accounts config: %w", err)
	}
	cfg.ensure()
	for name, account := range cfg.Accounts {
		account.Name = name
		if account.Subdomain == "" && account.BaseURL != "" {
			account.Subdomain = NormalizeSubdomain(account.BaseURL)
		}
		if account.BaseURL == "" && account.Subdomain != "" {
			account.BaseURL = BaseURLForSubdomain(account.Subdomain)
		}
		cfg.Accounts[name] = account
	}
	return &cfg, nil
}

func SaveAccounts(cfg *AccountsFile) error {
	if cfg == nil {
		return errors.New("nil accounts config")
	}
	cfg.ensure()
	for name, account := range cfg.Accounts {
		account.Name = name
		account.Subdomain = NormalizeSubdomain(account.Subdomain)
		account.BaseURL = BaseURLForSubdomain(account.Subdomain)
		cfg.Accounts[name] = account
	}
	path, err := AccountsPath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o600)
}

func (f *AccountsFile) ensure() {
	if f.Accounts == nil {
		f.Accounts = map[string]Account{}
	}
}

func (f *AccountsFile) Put(account Account) {
	f.ensure()
	account.Name = strings.TrimSpace(account.Name)
	account.Subdomain = NormalizeSubdomain(account.Subdomain)
	account.BaseURL = BaseURLForSubdomain(account.Subdomain)
	f.Accounts[account.Name] = account
}

func (f *AccountsFile) Remove(name string) {
	if f == nil {
		return
	}
	f.ensure()
	delete(f.Accounts, strings.TrimSpace(name))
	if f.Default == strings.TrimSpace(name) {
		f.Default = ""
	}
}

func (f *AccountsFile) SetDefault(name string) error {
	f.ensure()
	name = strings.TrimSpace(name)
	if name == "" {
		return errors.New("empty account name")
	}
	if _, ok := f.Accounts[name]; !ok {
		return fmt.Errorf("account %q not found", name)
	}
	f.Default = name
	return nil
}

func (f *AccountsFile) Get(name string) (Account, bool) {
	f.ensure()
	name = strings.TrimSpace(name)
	account, ok := f.Accounts[name]
	if ok {
		account.Name = name
	}
	return account, ok
}

func (f *AccountsFile) List() []Account {
	f.ensure()
	items := make([]Account, 0, len(f.Accounts))
	for name, account := range f.Accounts {
		account.Name = name
		items = append(items, account)
	}
	sort.Slice(items, func(i, j int) bool {
		return items[i].Name < items[j].Name
	})
	return items
}

func (f *AccountsFile) Resolve(name string) (Account, error) {
	f.ensure()
	name = strings.TrimSpace(name)
	if name != "" {
		account, ok := f.Get(name)
		if !ok {
			return Account{}, fmt.Errorf("account %q not found", name)
		}
		return account, nil
	}
	if f.Default != "" {
		if account, ok := f.Get(f.Default); ok {
			return account, nil
		}
	}
	if len(f.Accounts) == 1 {
		for name, account := range f.Accounts {
			account.Name = name
			return account, nil
		}
	}
	if len(f.Accounts) == 0 {
		return Account{}, errors.New("no saved accounts; use 'zen auth add'")
	}
	return Account{}, errors.New("multiple accounts configured; pass --account")
}

func NormalizeSubdomain(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "https://")
	v = strings.TrimPrefix(v, "http://")
	v = strings.TrimSpace(v)
	if i := strings.Index(v, "/"); i >= 0 {
		v = v[:i]
	}
	v = strings.TrimSuffix(v, "/")
	v = strings.TrimSuffix(v, ".zendesk.com")
	return strings.TrimSpace(v)
}

func BaseURLForSubdomain(subdomain string) string {
	subdomain = NormalizeSubdomain(subdomain)
	if subdomain == "" {
		return ""
	}
	return "https://" + subdomain + ".zendesk.com"
}
