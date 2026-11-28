package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/term"

	"github.com/99designs/keyring"

	"github.com/ngutman/zencli/internal/config"
	"github.com/ngutman/zencli/internal/secrets"
	"github.com/ngutman/zencli/internal/zendeskapi"
)

const (
	authTypeAPIToken = "api_token"
	authTypeOAuth    = "oauth_token"
)

var htmlTagPattern = regexp.MustCompile(`<[^>]+>`)

type attachmentRef struct {
	Index         int
	CommentID     int64
	CommentDate   string
	CommentPublic bool
	AuthorID      int64
	Attachment    zendeskapi.Attachment
}

func resolveCredentials(flags *RootFlags) (zendeskapi.Credentials, *config.Account, error) {
	accounts, err := config.LoadAccounts()
	if err != nil {
		return zendeskapi.Credentials{}, nil, err
	}

	var saved *config.Account
	if flags.Account != "" || !hasDirectOverrides(flags) {
		account, err := accounts.Resolve(flags.Account)
		if err != nil {
			if hasDirectOverrides(flags) {
				goto directOnly
			}
			return zendeskapi.Credentials{}, nil, err
		}
		saved = &account
	}

directOnly:
	var creds zendeskapi.Credentials
	authType := ""
	if saved != nil {
		creds.BaseURL = saved.BaseURL
		creds.Email = saved.Email
		authType = saved.AuthType
	}
	if flags.Subdomain != "" {
		creds.BaseURL = config.BaseURLForSubdomain(flags.Subdomain)
	}
	if flags.Email != "" {
		creds.Email = strings.TrimSpace(flags.Email)
	}
	if flags.APIToken != "" {
		authType = authTypeAPIToken
		creds.APIToken = flags.APIToken
	}
	if flags.OAuthToken != "" {
		authType = authTypeOAuth
		creds.OAuthToken = flags.OAuthToken
	}
	if authType == "" {
		return zendeskapi.Credentials{}, saved, errors.New("missing auth; use --account or pass --subdomain with --api-token/--oauth-token")
	}
	if saved != nil {
		switch authType {
		case authTypeAPIToken:
			if creds.APIToken == "" {
				token, err := secrets.GetSecret(secretKey(saved.Name, authTypeAPIToken))
				if err != nil {
					if isNotFoundSecret(err) {
						return zendeskapi.Credentials{}, saved, fmt.Errorf("no stored API token for account %q; use 'zen auth token set %s'", saved.Name, saved.Name)
					}
					return zendeskapi.Credentials{}, saved, err
				}
				creds.APIToken = token
			}
		case authTypeOAuth:
			if creds.OAuthToken == "" {
				token, err := secrets.GetSecret(secretKey(saved.Name, authTypeOAuth))
				if err != nil {
					if isNotFoundSecret(err) {
						return zendeskapi.Credentials{}, saved, fmt.Errorf("no stored OAuth token for account %q; use 'zen auth token set %s'", saved.Name, saved.Name)
					}
					return zendeskapi.Credentials{}, saved, err
				}
				creds.OAuthToken = token
			}
		}
	}
	if strings.TrimSpace(creds.BaseURL) == "" {
		return zendeskapi.Credentials{}, saved, errors.New("missing Zendesk subdomain; use --subdomain or a saved account")
	}
	switch authType {
	case authTypeAPIToken:
		if strings.TrimSpace(creds.Email) == "" {
			return zendeskapi.Credentials{}, saved, errors.New("API token auth requires --email or a saved account email")
		}
		if strings.TrimSpace(creds.APIToken) == "" {
			return zendeskapi.Credentials{}, saved, errors.New("missing API token")
		}
	case authTypeOAuth:
		if strings.TrimSpace(creds.OAuthToken) == "" {
			return zendeskapi.Credentials{}, saved, errors.New("missing OAuth token")
		}
	default:
		return zendeskapi.Credentials{}, saved, fmt.Errorf("unsupported auth type %q", authType)
	}
	return creds, saved, nil
}

func resolveClient(flags *RootFlags) (*zendeskapi.Client, *config.Account, error) {
	creds, account, err := resolveCredentials(flags)
	if err != nil {
		return nil, nil, err
	}
	client, err := zendeskapi.New(creds)
	if err != nil {
		return nil, nil, err
	}
	return client, account, nil
}

func hasDirectOverrides(flags *RootFlags) bool {
	if flags == nil {
		return false
	}
	return strings.TrimSpace(flags.Subdomain) != "" ||
		strings.TrimSpace(flags.Email) != "" ||
		strings.TrimSpace(flags.APIToken) != "" ||
		strings.TrimSpace(flags.OAuthToken) != ""
}

func secretKey(accountName, authType string) string {
	switch authType {
	case authTypeAPIToken:
		return "api-token:" + accountName
	case authTypeOAuth:
		return "oauth-token:" + accountName
	default:
		return authType + ":" + accountName
	}
}

func promptSecret(prompt string, noInput bool) (string, error) {
	if noInput {
		return "", errors.New("no input allowed; pass --token")
	}
	if term.IsTerminal(int(os.Stdin.Fd())) {
		_, _ = fmt.Fprint(os.Stderr, prompt+": ")
		value, err := term.ReadPassword(int(os.Stdin.Fd()))
		_, _ = fmt.Fprintln(os.Stderr)
		if err != nil {
			return "", err
		}
		return strings.TrimSpace(string(value)), nil
	}
	_, _ = fmt.Fprint(os.Stderr, prompt+": ")
	reader := bufio.NewReader(os.Stdin)
	value, err := reader.ReadString('\n')
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(value), nil
}

func lookupUser(users []zendeskapi.User, id int64) string {
	for _, user := range users {
		if user.ID == id {
			if user.Email != "" {
				return fmt.Sprintf("%s <%s>", user.Name, user.Email)
			}
			return user.Name
		}
	}
	if id == 0 {
		return ""
	}
	return strconv.FormatInt(id, 10)
}

func lookupGroup(groups []zendeskapi.Group, id int64) string {
	for _, group := range groups {
		if group.ID == id {
			return group.Name
		}
	}
	if id == 0 {
		return ""
	}
	return strconv.FormatInt(id, 10)
}

func lookupOrganization(orgs []zendeskapi.Organization, id int64) string {
	for _, org := range orgs {
		if org.ID == id {
			return org.Name
		}
	}
	if id == 0 {
		return ""
	}
	return strconv.FormatInt(id, 10)
}

func commentBody(comment zendeskapi.Comment) string {
	if strings.TrimSpace(comment.PlainBody) != "" {
		return strings.TrimSpace(comment.PlainBody)
	}
	if strings.TrimSpace(comment.Body) != "" {
		return strings.TrimSpace(comment.Body)
	}
	if strings.TrimSpace(comment.HTMLBody) != "" {
		return strings.TrimSpace(htmlTagPattern.ReplaceAllString(comment.HTMLBody, " "))
	}
	return ""
}

func flattenAttachments(comments []zendeskapi.Comment, max int) []attachmentRef {
	items := make([]attachmentRef, 0)
	for _, comment := range comments {
		for _, attachment := range comment.Attachments {
			items = append(items, attachmentRef{
				Index:         len(items) + 1,
				CommentID:     comment.ID,
				CommentDate:   comment.CreatedAt,
				CommentPublic: comment.Public,
				AuthorID:      comment.AuthorID,
				Attachment:    attachment,
			})
			if max > 0 && len(items) >= max {
				return items
			}
		}
	}
	return items
}

func formatBytes(size int64) string {
	const unit = 1024
	if size < unit {
		return fmt.Sprintf("%d B", size)
	}
	div, exp := int64(unit), 0
	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %ciB", float64(size)/float64(div), "KMGTPE"[exp])
}

func browserTicketURL(baseURL string, ticketID int64) string {
	baseURL = strings.TrimSuffix(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return ""
	}
	return fmt.Sprintf("%s/agent/tickets/%d", baseURL, ticketID)
}

func parseInt64(input string, name string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(input), 10, 64)
	if err != nil || id <= 0 {
		return 0, usage("invalid " + name)
	}
	return id, nil
}

func buildTicketInclude(values ...string) string {
	seen := map[string]bool{}
	items := make([]string, 0, len(values))
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			item = strings.TrimSpace(item)
			if item == "" || seen[item] {
				continue
			}
			seen[item] = true
			items = append(items, item)
		}
	}
	sort.Strings(items)
	return strings.Join(items, ",")
}

func buildSearchInclude(values string) string {
	values = strings.TrimSpace(values)
	if values == "" {
		return ""
	}
	parts := make([]string, 0)
	for _, item := range strings.Split(values, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			parts = append(parts, item)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "tickets(" + strings.Join(parts, ",") + ")"
}

func safeFilename(name string) string {
	name = strings.TrimSpace(name)
	if name == "" {
		return "attachment"
	}
	var b strings.Builder
	for _, r := range name {
		switch {
		case unicode.IsLetter(r), unicode.IsDigit(r):
			b.WriteRune(r)
		case r == '.', r == '-', r == '_':
			b.WriteRune(r)
		default:
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-.")
	if out == "" {
		return "attachment"
	}
	return out
}

func uniquePath(path string, overwrite bool) string {
	if overwrite {
		return path
	}
	if _, err := os.Stat(path); errors.Is(err, os.ErrNotExist) {
		return path
	}
	ext := filepath.Ext(path)
	base := strings.TrimSuffix(path, ext)
	for i := 2; ; i++ {
		candidate := fmt.Sprintf("%s-%d%s", base, i, ext)
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate
		}
	}
}

func isNotFoundSecret(err error) bool {
	return errors.Is(err, keyring.ErrKeyNotFound)
}
