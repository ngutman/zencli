# zencli spec

## Goal

Build a fast, script-friendly Zendesk CLI with a UX similar to `gogcli`:

- clean command tree
- JSON-first output for automation
- good human-readable output for terminal use
- stable plain/TSV mode for shell pipelines
- multiple saved accounts/profiles
- secure token storage

Initial scope:

1. Search tickets using Zendesk search syntax and friendly flags
2. Fetch ticket content, including:
   - ticket metadata
   - full conversation/comments
   - screenshots and other attachments
   - optional audit trail for deeper history
3. Support one safe ticket update flow:
   - reassign the ticket team/group
   - add a private internal note

Implementation note:

- the current codebase is a mostly read-focused MVP with one narrow safe write flow
- the implemented auth UX currently uses global flags for `--subdomain`, `--email`, `--api-token`, and `--oauth-token`
- `zen auth add <name> --auth api_token|oauth_token` prompts for a secret unless you pass `--token` or a direct token flag
- the first write flow is limited to reassigning a ticket team/group and adding private internal notes

## Inspiration: gogcli-style UX

Follow these `gogcli` patterns:

- root binary with terse name: `zen`
- global flags like `--json`, `--plain`, `--account`, `--color`, `--no-input`
- predictable subcommands
- human output to stdout, hints/progress to stderr when needed
- action-first aliases where useful
- parseable JSON envelopes for scripts
- no magic TUI required for day one

## Non-goals for v1

- broad ticket mutation support beyond the narrow safe update flow
- public ticket replies from the CLI without explicit approval guardrails
- managing macros, views, triggers, SLAs
- omnichannel / chat agent actions
- full admin surface
- browser-only OAuth app flow for public distribution

These can come later.

## Binary and command naming

Recommended binary name: `zen`

Examples:

```bash
zen tickets search --group "Support" --status open
zen tickets content 12345
zen search --group "Support" --status open
zen read 12345
```

Action-first aliases:

- `zen search` -> `zen tickets search`
- `zen get <id>` -> `zen tickets get <id>`
- `zen read <id>` -> `zen tickets content <id>`
- `zen download <ticket-id>` -> `zen tickets attachments download <ticket-id>`

## Global flags

```text
--color=auto|always|never
--json                Output JSON to stdout
--plain               Stable TSV output to stdout
--account NAME        Saved Zendesk profile/account
--subdomain NAME      Override Zendesk subdomain
--email EMAIL         Override Zendesk email
--api-token TOKEN     Override API token directly
--oauth-token TOKEN   Override OAuth bearer token directly
--no-input            Never prompt; fail instead
--verbose             Debug logging
--version             Print version
```

Environment:

```text
ZEN_ACCOUNT
ZEN_SUBDOMAIN
ZEN_EMAIL
ZEN_API_TOKEN
ZEN_OAUTH_TOKEN
ZEN_COLOR
ZEN_JSON=1
ZEN_PLAIN=1
```

## Output model

Default: human-friendly text tables / sections.

Machine modes:

- `--json`: structured JSON
- `--plain`: stable TSV, no ANSI colors, no alignment tricks

Rules:

- stdout is reserved for result data
- stderr is used for warnings, progress, pagination hints, rate-limit warnings
- colors disabled automatically for `--json` and `--plain`

## Auth and saved accounts

Zendesk officially supports:

- API token via Basic auth: `{email}/token:{api_token}`
- OAuth access token via `Authorization: Bearer ...`

For internal CLI usage, support both.

### Recommended v1 auth model

Use named saved accounts, similar to `gogcli` account selection:

```bash
zen auth add work --subdomain acme --email you@example.com --api-token
zen auth add prod --subdomain acme-prod --email you@example.com --oauth-token
zen auth list
zen auth default work
```

Prompt for secrets unless `--no-input`.

### Secret storage

- config dir: `$(os.UserConfigDir())/zencli/`
- non-secret metadata: `accounts.json`
- secrets: OS keychain via `github.com/99designs/keyring`
- keyring service name: `zencli`
- key format:
  - `api-token:<account>`
  - `oauth-token:<account>`

### Account record

```json
{
  "name": "work",
  "subdomain": "acme",
  "email": "you@example.com",
  "auth_type": "api_token",
  "base_url": "https://acme.zendesk.com"
}
```

## Command tree

### Root

```text
zen
  auth
  tickets
  groups
  users
  config
  version
  completion
```

### Action aliases

```text
zen search ...
zen get <ticket-id>
zen read <ticket-id>
zen download <ticket-id>
```

## Commands

## `zen auth`

```text
zen auth add <name> --subdomain SUBDOMAIN --email EMAIL [--api-token|--oauth-token]
zen auth list
zen auth get <name>
zen auth remove <name>
zen auth default <name>
zen auth token set <name>
zen auth token delete <name>
zen auth test [<name>]
```

Behavior:

- `auth add` stores account metadata and prompts for the secret
- `auth test` calls a cheap authenticated endpoint to verify access
- `auth get` never prints secrets

## `zen tickets`

```text
zen tickets search [TEXT...] [flags]
zen tickets get <ticket-id>
zen tickets tags <ticket-id>
zen tickets content <ticket-id> [flags]
zen tickets comments <ticket-id> [flags]
zen tickets audits <ticket-id> [flags]
zen tickets update <ticket-id> [flags]
zen tickets attachments list <ticket-id> [flags]
zen tickets attachments download <ticket-id> [flags]
zen tickets url <ticket-id>
```

### `zen tickets search`

Two modes:

1. Friendly flags compiled into Zendesk query syntax
2. Raw query passthrough

#### Friendly search flags

```text
--text TEXT                 Free-text terms
--status STATUS             Repeatable
--priority PRIORITY         Repeatable
--type TYPE
--group GROUP               Group name or id
--assignee VALUE            me|none|name|email|id
--requester VALUE
--organization VALUE
--tag TAG                   Repeatable
--created-after DATE
--created-before DATE
--updated-after DATE
--updated-before DATE
--sort-by updated_at|created_at|priority|status|ticket_type
--sort-order asc|desc
--raw-query                 Treat positional args as full Zendesk query
--max N                     Max results to emit locally
--page N                    Offset page for Search API
--per-page N                1-100
--include users,groups,organizations
```

#### Examples

```bash
zen tickets search --group "Support" --status open
zen tickets search --assignee me --tag billing --status open
zen tickets search --raw-query 'type:ticket status<solved group:"Customer Support"'
zen search --group "Tier 2" --assignee none --status new
```

#### Human output columns

Default search columns:

```text
id  status  priority  subject  requester  assignee  group  updated_at
```

Optional `--long` could add:

- ticket type
- organization
- tags summary
- created_at

#### JSON output

```json
{
  "results": [ ...tickets ],
  "count": 123,
  "next_page": "...",
  "previous_page": null,
  "query": "type:ticket status:open group:\"Support\""
}
```

### `zen tickets get <ticket-id>`

Fetch ticket metadata only.

Maps to:

- `GET /api/v2/tickets/{ticket_id}`

Human output:

```text
id
subject
status
priority
type
requester
assignee
group
organization
created_at
updated_at
tags
url
```

### `zen tickets tags <ticket-id>`

Fetch the tags for one ticket only.

Why this command should exist even though `tickets get` already includes tags:

- lighter read path for scripts that only need tags
- avoids fetching unrelated metadata when tags are the only thing you care about
- provides stable output tailored for shell pipelines and tag audits

Maps to:

- `GET /api/v2/tickets/{ticket_id}/tags`

Flags:

```text
--sort alpha|none          Optional local sort. Default: none/preserve API order
```

Human output:

```text
#12345 tags (3)
billing
enterprise
refund
```

Plain output:

```text
ticket_id  tag
12345      billing
12345      enterprise
12345      refund
```

JSON output:

```json
{
  "ticket_id": 12345,
  "tags": ["billing", "enterprise", "refund"]
}
```

Notes:

- empty tag sets should still succeed and return an empty list
- preserve the API order by default; optionally allow local alphabetical sort later
- this is a read-only command; tag mutation belongs in separate write flows

### `zen tickets comments <ticket-id>`

Fetch comments only.

Maps to:

- `GET /api/v2/tickets/{ticket_id}/comments`

Flags:

```text
--sort asc|desc
--include-users
--include-inline-images
--page-after CURSOR
--page N
--per-page N
```

Human output:

- one section per comment
- author
- visibility (`public` / `private`)
- created_at
- rendered text body preview
- attachment summary

JSON output:

```json
{
  "comments": [...],
  "users": [...],
  "meta": {
    "next_page": "..."
  }
}
```

### `zen tickets content <ticket-id>`

Primary “read the ticket” command.

This is the core v1 command.

It should combine:

1. ticket metadata
2. comments
3. attachment metadata
4. optionally attachment downloads
5. optionally audits

Flags:

```text
--comments-only
--audits
--include-users
--include-inline-images
--download
--out-dir DIR
--max-comments N
--max-attachments N
--redact-private        Hide bodies of private/internal notes in human mode
```

Default behavior:

- call `tickets/{id}`
- call `tickets/{id}/comments?include=users&include_inline_images=true`
- flatten attachments from all comments
- show a readable chronological thread

Human output layout:

```text
#12345  open  high
Subject: Login broken on iPad
Requester: Jane Doe <jane@example.com>
Assignee: Alex Smith
Group: Tier 2
Updated: 2026-03-17T10:11:12Z
Tags: ios, login, enterprise

--- Comment 1 (public) ---
Author: Jane Doe
Date: ...
Body: ...
Attachments:
- screenshot.png (image/png, 231 KB)

--- Comment 2 (private) ---
Author: Alex Smith
Date: ...
Body: ...
```

JSON output:

```json
{
  "ticket": {...},
  "comments": [...],
  "users": [...],
  "attachments": [...],
  "downloads": [...],
  "audits": null
}
```

### `zen tickets audits <ticket-id>`

For deep inspection and non-comment history.

Maps to:

- `GET /api/v2/tickets/{ticket_id}/audits`

Useful for:

- field changes
- automation history
- chat/messaging events
- exact update ordering

Flags:

```text
--filter-event TYPE      Repeatable
--sort asc|desc
--page-after CURSOR
--page N
--per-page N
```

Human output:

- audit timestamp
- author
- compact event summary list

### `zen tickets update <ticket-id>`

Safe ticket mutation command.

Supports:

1. changing the assigned team/group
2. adding an internal note
3. doing both in one update call / audit event

Maps to:

- `PUT /api/v2/tickets/{ticket_id}`

Flags:

```text
--team TEAM_OR_ID          Exact group name match or numeric group id
--note TEXT                Internal note body
--note-file PATH           Read internal note body from a file
```

Safety rules:

- at least one of `--team` or `--note` / `--note-file` is required
- `--note` and `--note-file` are mutually exclusive
- when a note is sent, the request must always include `comment.public=false`
- the CLI must not expose a public reply flag in this command
- the API client should reject public comments unless a caller explicitly opts in with a separate approval signal
- team names should resolve by exact case-insensitive group-name match to avoid ambiguous reassignments

Example request body:

```json
{
  "ticket": {
    "group_id": 123456,
    "comment": {
      "body": "Internal handoff: moving this to Tier 2.",
      "public": false
    }
  }
}
```

Human output should confirm:

- ticket id
- subject / status
- team name and id when changed
- whether a private note was added
- browser URL when available

### `zen tickets attachments list <ticket-id>`

List flattened attachments across all comments.

Flags:

```text
--include-inline-images
```

Human output columns:

```text
attachment_id  comment_id  file_name  content_type  size  inline  url
```

### `zen tickets attachments download <ticket-id>`

Download all attachments for a ticket.

Flags:

```text
--out-dir DIR
--include-inline-images
--comment-id ID            Limit to one comment
--attachment-id ID         Download a single attachment
--only-images
--overwrite
```

Output directory suggestion:

```text
./ticket-12345/
  0001-screenshot.png
  0002-console-log.txt
```

### `zen tickets url <ticket-id>`

Print browser URL:

```text
https://{subdomain}.zendesk.com/agent/tickets/{ticket_id}
```

## `zen groups`

Useful helper for search construction.

```text
zen groups list [--max N]
zen groups get <group-id>
zen groups members <group-id> [--max N]
```

Why include it early:

- “assigned to a team” in Zendesk usually means group
- users often know team names but not IDs

## `zen users`

Useful helper for assignee/requester resolution.

```text
zen users search <query> [--role ROLE] [--max N]
zen users get <user-id>
zen users groups <user-id>
```

## Search query compilation

To keep the CLI ergonomic, friendly flags should compile to official Zendesk search terms.

Examples:

- `--group "Support"` -> `group:"Support"`
- `--assignee me` -> `assignee:me`
- `--assignee none` -> `assignee:none`
- `--status open --status pending` -> `status:open status:pending`
- `--tag billing --tag refund` -> `tags:billing tags:refund`
- `--updated-after 2026-03-01` -> `updated>2026-03-01`

Positional text terms are appended to the query.

Compiled query example:

```text
type:ticket group:"Tier 2" assignee:none status:open tags:billing refund
```

## API mapping

### Search

Primary:

- `GET /api/v2/search?query=...`

Notes:

- returns up to 100 results per page
- hard limit of 1,000 results per query
- for larger result sets, later add `search export`
- search indexing may lag by a few minutes

### Ticket metadata

- `GET /api/v2/tickets/{ticket_id}`

Note:

- this does **not** return the full conversation thread
- only the first comment is available via `description`

### Ticket tags

Primary dedicated endpoint:

- `GET /api/v2/tickets/{ticket_id}/tags`

Notes:

- use this for a focused tags-only read path
- `GET /api/v2/tickets/{ticket_id}` also includes `tags`, but returns more metadata than needed for tag-only automation

### Ticket comments

- `GET /api/v2/tickets/{ticket_id}/comments`

Notes:

- up to 100 comments per page
- default sort ascending by creation date
- supports `include=users`
- supports `include_inline_images=true`
- attachments are attached to comments, not tickets directly

### Ticket audits

- `GET /api/v2/tickets/{ticket_id}/audits`

Notes:

- use for field changes and deeper history
- useful for chat/messaging-related events

### Attachment details

- `GET /api/v2/attachments/{attachment_id}`

Optional in v1. Usually attachment metadata from comments is enough.

## Attachment handling and security

Important Zendesk behavior:

- attachment `content_url` can point to externally hosted files
- CLI must not blindly forward Zendesk auth headers to third-party hosts

Rule:

- if download host matches the Zendesk instance host, send auth
- otherwise download without Zendesk auth
- provide `--unsafe-forward-auth` only if ever truly needed, and default it off

When downloading, preserve metadata:

```json
{
  "attachment_id": 123,
  "comment_id": 456,
  "file_name": "screenshot.png",
  "content_type": "image/png",
  "size": 123456,
  "path": "./ticket-12345/0001-screenshot.png"
}
```

## Pagination

V1 requirements:

- search: support offset pagination parameters
- comments/audits: support both offset and cursor params where applicable, but expose a simple interface
- always surface `next_page` or next cursor in JSON
- human mode can print a short stderr hint like `more results available`

## Errors and exit codes

Suggested stable exit codes:

```text
0  success
1  generic error
2  usage / validation error
3  auth failure
4  not found
5  rate limited
6  partial success
```

## Implementation phases

### Phase 1: usable reader CLI

- auth profiles
- `tickets search`
- `tickets get`
- `tickets tags`
- `tickets comments`
- `tickets content`
- `tickets attachments list`
- `tickets attachments download`
- `tickets url`
- `groups list`
- `users search`

### Phase 2: better search + deep inspection

- query compiler polish
- `tickets audits`
- `groups members`
- `users groups`
- `search export` for >1000 results
- browser opening helpers

### Phase 3: write workflows

- safe update flow for internal note + team/group reassignment
- public reply with explicit approval guardrails
- update assignee/group/status/tags more broadly
- bulk updates

## Recommended Go layout

```text
cmd/zen/main.go
internal/cmd/root.go
internal/cmd/auth.go
internal/cmd/tickets.go
internal/cmd/tickets_search.go
internal/cmd/tickets_get.go
internal/cmd/tickets_tags.go
internal/cmd/tickets_comments.go
internal/cmd/tickets_content.go
internal/cmd/tickets_attachments.go
internal/cmd/groups.go
internal/cmd/users.go
internal/config/
internal/secrets/
internal/zendeskapi/
internal/outfmt/
internal/ui/
```

## Libraries

Recommended:

- `github.com/alecthomas/kong` for CLI parsing
- `github.com/99designs/keyring` for secrets
- standard `net/http`
- `github.com/muesli/termenv` for color behavior

## Open questions

1. Binary name: `zen`, `zd`, or `zencli`?
2. Should v1 default `tickets content` to include audits, or keep audits opt-in?
3. Should `--account` mean a saved profile name, or do you want `--profile` and `--account` separately?
4. Should the first release stop at safe private updates, or expand into broader write actions?
5. Should attachment download dedupe by content hash or preserve all originals?

## Official API constraints this spec is built around

- Zendesk Search API is paginated, max 100 per page, with a 1,000 result cap per query
- `tickets/{id}` does not include the full thread
- full conversation comes from `tickets/{id}/comments`
- attachments live on comments, and inline images require `include_inline_images=true`
- comments can sideload users, but search cannot directly sideload comments/attachments
- auth should support API token or OAuth bearer token
