# Authentication

`zencli` currently supports two auth modes:

1. **Zendesk API token**
2. **Imported OAuth bearer token**

## Recommended auth model

Use saved accounts/profiles:

```bash
./bin/zen auth add work --subdomain acme --email you@example.com --auth api_token
./bin/zen auth add work-oauth --subdomain acme --auth oauth_token
```

Secrets are stored via the OS keyring using the `zencli` service name.

## API token auth

Zendesk API token auth uses:

```text
{email}/token:{api_token}
```

### Do I need admin access?

Usually yes.

Creating a Zendesk API token typically requires:

- **administrator access**
- API token access enabled for the account

### Where to create the token

In Zendesk Admin Center:

```text
Apps and integrations → APIs → API tokens
```

### Add an API-token account

Prompt for the token securely:

```bash
./bin/zen auth add work \
  --subdomain acme \
  --email you@example.com \
  --auth api_token
```

Pass the token directly:

```bash
./bin/zen auth add work \
  --subdomain acme \
  --email you@example.com \
  --api-token "$ZENDESK_API_TOKEN"
```

### Test it

```bash
./bin/zen auth test work
```

## OAuth bearer token auth

Current support is **token import only**.

That means:

- you can store an existing OAuth access token
- `zencli` will use it as `Authorization: Bearer ...`
- `zencli` does **not yet** implement:
  - browser login flow
  - auth-code exchange
  - refresh tokens
  - automatic token refresh

### Add an OAuth-token account

Prompt for the token securely:

```bash
./bin/zen auth add work-oauth \
  --subdomain acme \
  --auth oauth_token
```

Pass the token directly:

```bash
./bin/zen auth add work-oauth \
  --subdomain acme \
  --oauth-token "$ZENDESK_OAUTH_TOKEN"
```

## Direct credentials mode

You can skip saved profiles and pass credentials directly on commands.

### API token direct mode

```bash
./bin/zen \
  --subdomain acme \
  --email you@example.com \
  --api-token "$ZENDESK_API_TOKEN" \
  tickets search --status open
```

### OAuth token direct mode

```bash
./bin/zen \
  --subdomain acme \
  --oauth-token "$ZENDESK_OAUTH_TOKEN" \
  tickets get 12345
```

## Managing saved accounts

List accounts:

```bash
./bin/zen auth list
```

Show one account:

```bash
./bin/zen auth get work
```

Set default account:

```bash
./bin/zen auth default work
```

Replace a stored secret:

```bash
./bin/zen auth token set work
```

Delete a stored secret:

```bash
./bin/zen auth token delete work
```

Remove a saved account:

```bash
./bin/zen auth remove work
```

## Environment variables

Supported env vars:

- `ZEN_ACCOUNT`
- `ZEN_SUBDOMAIN`
- `ZEN_EMAIL`
- `ZEN_API_TOKEN`
- `ZEN_OAUTH_TOKEN`
- `ZEN_KEYRING_PASSWORD`

Examples:

```bash
export ZEN_ACCOUNT=work
./bin/zen tickets search --status open
```

```bash
export ZEN_SUBDOMAIN=acme
export ZEN_EMAIL=you@example.com
export ZEN_API_TOKEN=...
./bin/zen tickets get 12345
```

## Keyring storage

Saved account metadata lives in:

```text
$(os.UserConfigDir())/zencli/accounts.json
```

Secrets live in the OS keyring.

If the keyring falls back to the file backend in a non-interactive environment, set:

```bash
export ZEN_KEYRING_PASSWORD=...
```

## Security notes

- API tokens and OAuth tokens should be treated like passwords.
- Rotate tokens if they were accidentally exposed.
- Zendesk API token access is effectively bounded by the role of the Zendesk user you authenticate as.
- For safer testing, prefer a lower-privilege Zendesk user over an admin-backed token.
- If you need true scoped / revocable API access, OAuth is the better long-term model.

## Future auth work

Planned:

- browser-based Zendesk OAuth login flow
- callback listener for auth-code flow
- refresh-token storage
- auto-refreshing access tokens
