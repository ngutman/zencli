package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/ngutman/zencli/internal/config"
	"github.com/ngutman/zencli/internal/secrets"
)

type AuthCmd struct {
	Add     AuthAddCmd     `cmd:"" name:"add" help:"Add or update a saved account"`
	List    AuthListCmd    `cmd:"" name:"list" help:"List saved accounts"`
	Get     AuthGetCmd     `cmd:"" name:"get" help:"Show one saved account"`
	Remove  AuthRemoveCmd  `cmd:"" name:"remove" aliases:"rm,delete" help:"Remove a saved account"`
	Default AuthDefaultCmd `cmd:"" name:"default" help:"Set default account"`
	Token   AuthTokenCmd   `cmd:"" name:"token" help:"Manage stored account secrets"`
	Test    AuthTestCmd    `cmd:"" name:"test" help:"Test authentication"`
}

type AuthAddCmd struct {
	Name  string `arg:"" name:"name" help:"Saved account name"`
	Auth  string `name:"auth" help:"Auth type used for this account when prompting for a token (api_token|oauth_token)"`
	Token string `name:"token" help:"Secret token value (otherwise prompt securely)"`
}

type AuthListCmd struct{}

type AuthGetCmd struct {
	Name string `arg:"" name:"name" help:"Saved account name"`
}

type AuthRemoveCmd struct {
	Name string `arg:"" name:"name" help:"Saved account name"`
}

type AuthDefaultCmd struct {
	Name string `arg:"" name:"name" help:"Saved account name"`
}

type AuthTokenCmd struct {
	Set    AuthTokenSetCmd    `cmd:"" name:"set" help:"Set or replace a stored account secret"`
	Delete AuthTokenDeleteCmd `cmd:"" name:"delete" help:"Delete a stored account secret"`
}

type AuthTokenSetCmd struct {
	Name  string `arg:"" name:"name" help:"Saved account name"`
	Token string `name:"token" help:"Secret token value (otherwise prompt securely)"`
}

type AuthTokenDeleteCmd struct {
	Name string `arg:"" name:"name" help:"Saved account name"`
}

type AuthTestCmd struct {
	Name string `arg:"" optional:"" name:"name" help:"Saved account name"`
}

func (c *AuthAddCmd) Run(app *AppContext, flags *RootFlags) error {
	name := strings.TrimSpace(c.Name)
	if name == "" {
		return usage("empty account name")
	}
	subdomain := config.NormalizeSubdomain(flags.Subdomain)
	if subdomain == "" {
		return usage("--subdomain is required")
	}
	email := strings.TrimSpace(flags.Email)
	authType := strings.TrimSpace(c.Auth)
	if flags.APIToken != "" && flags.OAuthToken != "" {
		return usage("choose only one of --api-token or --oauth-token")
	}
	if flags.APIToken != "" {
		authType = authTypeAPIToken
	}
	if flags.OAuthToken != "" {
		authType = authTypeOAuth
	}
	if authType == "" {
		return usage("set --auth api_token|oauth_token or pass --api-token/--oauth-token")
	}
	if authType == authTypeAPIToken && email == "" {
		return usage("--email is required for API token auth")
	}
	token := strings.TrimSpace(c.Token)
	if token == "" {
		if authType == authTypeAPIToken {
			token = strings.TrimSpace(flags.APIToken)
		} else {
			token = strings.TrimSpace(flags.OAuthToken)
		}
	}
	if token == "" {
		label := "API token"
		if authType == authTypeOAuth {
			label = "OAuth token"
		}
		var err error
		token, err = promptSecret(label, flags.NoInput)
		if err != nil {
			return err
		}
	}
	if token == "" {
		return usage("empty token")
	}

	accounts, err := config.LoadAccounts()
	if err != nil {
		return err
	}
	account := config.Account{
		Name:      name,
		Subdomain: subdomain,
		Email:     email,
		AuthType:  authType,
		BaseURL:   config.BaseURLForSubdomain(subdomain),
	}
	accounts.Put(account)
	defaultChanged := false
	if accounts.Default == "" {
		accounts.Default = name
		defaultChanged = true
	}
	if err := secrets.SetSecret(secretKey(name, authType), token); err != nil {
		return err
	}
	if err := config.SaveAccounts(accounts); err != nil {
		return err
	}
	otherType := authTypeAPIToken
	if authType == authTypeAPIToken {
		otherType = authTypeOAuth
	}
	_ = secrets.DeleteSecret(secretKey(name, otherType))

	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"account": account, "default_changed": defaultChanged})
	}
	return app.PrintKeyValues([][2]string{
		{"name", account.Name},
		{"subdomain", account.Subdomain},
		{"email", account.Email},
		{"auth_type", account.AuthType},
		{"base_url", account.BaseURL},
		{"default", fmt.Sprintf("%t", accounts.Default == account.Name)},
	})
}

func (AuthListCmd) Run(app *AppContext) error {
	accounts, err := config.LoadAccounts()
	if err != nil {
		return err
	}
	items := accounts.List()
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"default": accounts.Default, "accounts": items})
	}
	rows := make([][]string, 0, len(items))
	for _, item := range items {
		marker := ""
		if accounts.Default == item.Name {
			marker = "*"
		}
		rows = append(rows, []string{marker, item.Name, item.Subdomain, item.Email, item.AuthType})
	}
	return app.PrintTable([]string{"default", "name", "subdomain", "email", "auth_type"}, rows)
}

func (c *AuthGetCmd) Run(app *AppContext) error {
	accounts, err := config.LoadAccounts()
	if err != nil {
		return err
	}
	account, ok := accounts.Get(c.Name)
	if !ok {
		return &ExitError{Code: 4, Err: fmt.Errorf("account %q not found", c.Name)}
	}
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"account": account, "default": accounts.Default == account.Name})
	}
	return app.PrintKeyValues([][2]string{
		{"name", account.Name},
		{"subdomain", account.Subdomain},
		{"email", account.Email},
		{"auth_type", account.AuthType},
		{"base_url", account.BaseURL},
		{"default", fmt.Sprintf("%t", accounts.Default == account.Name)},
	})
}

func (c *AuthRemoveCmd) Run(app *AppContext) error {
	accounts, err := config.LoadAccounts()
	if err != nil {
		return err
	}
	account, ok := accounts.Get(c.Name)
	if !ok {
		return &ExitError{Code: 4, Err: fmt.Errorf("account %q not found", c.Name)}
	}
	accounts.Remove(c.Name)
	if accounts.Default == "" && len(accounts.Accounts) == 1 {
		for name := range accounts.Accounts {
			accounts.Default = name
		}
	}
	if err := config.SaveAccounts(accounts); err != nil {
		return err
	}
	_ = secrets.DeleteSecret(secretKey(account.Name, authTypeAPIToken))
	_ = secrets.DeleteSecret(secretKey(account.Name, authTypeOAuth))
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"removed": account.Name})
	}
	_, err = fmt.Fprintf(app.Stdout, "removed\t%s\n", account.Name)
	return err
}

func (c *AuthDefaultCmd) Run(app *AppContext) error {
	accounts, err := config.LoadAccounts()
	if err != nil {
		return err
	}
	if err := accounts.SetDefault(c.Name); err != nil {
		return &ExitError{Code: 4, Err: err}
	}
	if err := config.SaveAccounts(accounts); err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"default": accounts.Default})
	}
	_, err = fmt.Fprintf(app.Stdout, "default\t%s\n", accounts.Default)
	return err
}

func (c *AuthTokenSetCmd) Run(app *AppContext, flags *RootFlags) error {
	accounts, err := config.LoadAccounts()
	if err != nil {
		return err
	}
	account, ok := accounts.Get(c.Name)
	if !ok {
		return &ExitError{Code: 4, Err: fmt.Errorf("account %q not found", c.Name)}
	}
	token := strings.TrimSpace(c.Token)
	if token == "" {
		label := "API token"
		if account.AuthType == authTypeOAuth {
			label = "OAuth token"
		}
		token, err = promptSecret(label, flags.NoInput)
		if err != nil {
			return err
		}
	}
	if token == "" {
		return usage("empty token")
	}
	if err := secrets.SetSecret(secretKey(account.Name, account.AuthType), token); err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"updated": account.Name})
	}
	_, err = fmt.Fprintf(app.Stdout, "updated\t%s\n", account.Name)
	return err
}

func (c *AuthTokenDeleteCmd) Run(app *AppContext) error {
	accounts, err := config.LoadAccounts()
	if err != nil {
		return err
	}
	account, ok := accounts.Get(c.Name)
	if !ok {
		return &ExitError{Code: 4, Err: fmt.Errorf("account %q not found", c.Name)}
	}
	if err := secrets.DeleteSecret(secretKey(account.Name, account.AuthType)); err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"deleted": account.Name})
	}
	_, err = fmt.Fprintf(app.Stdout, "deleted\t%s\n", account.Name)
	return err
}

func (c *AuthTestCmd) Run(app *AppContext, flags *RootFlags) error {
	testFlags := *flags
	if strings.TrimSpace(c.Name) != "" {
		testFlags.Account = c.Name
	}
	client, account, err := resolveClient(&testFlags)
	if err != nil {
		return err
	}
	me, err := client.GetCurrentUser(context.Background())
	if err != nil {
		return err
	}
	accountName := strings.TrimSpace(testFlags.Account)
	if accountName == "" && account != nil {
		accountName = account.Name
	}
	result := map[string]any{
		"account": account,
		"user":    me.User,
		"ok":      true,
	}
	if app.IsJSON() {
		return app.WriteJSON(result)
	}
	return app.PrintKeyValues([][2]string{
		{"ok", "true"},
		{"account", accountName},
		{"user", me.User.Name},
		{"email", me.User.Email},
		{"role", me.User.Role},
	})
}
