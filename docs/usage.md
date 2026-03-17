# Usage

This guide focuses on the current mostly-read CLI plus the safe ticket update flow for team reassignment and internal notes.

## Global flags

These flags work on all commands:

```text
--json
--plain
--account NAME
--subdomain NAME
--email EMAIL
--api-token TOKEN
--oauth-token TOKEN
--no-input
--verbose
```

Examples:

```bash
./bin/zen --account work tickets get 12345
./bin/zen --json --account work tickets search --status open
./bin/zen --plain --account work tickets attachments list 12345
```

## Top-level command tree

```text
zen
  auth
  tickets
  groups
  users
  version
```

Action aliases:

```text
zen search ...
zen get <ticket-id>
zen read <ticket-id>
zen download <ticket-id>
```

## Auth

List saved accounts:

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

Test auth:

```bash
./bin/zen auth test work
```

See `docs/auth.md` for full auth details.

## Ticket search

### Friendly filters

Search by group:

```bash
./bin/zen --account work tickets search --group "Extract"
```

Search by assignee:

```bash
./bin/zen --account work tickets search --assignee "Extract Team"
```

Search by status + tags:

```bash
./bin/zen --account work tickets search \
  --status open \
  --tag billing \
  --tag urgent
```

Search by date range:

```bash
./bin/zen --account work tickets search \
  --updated-after 2026-03-01 \
  --updated-before 2026-03-17
```

### Raw query passthrough

```bash
./bin/zen --account work tickets search \
  --raw-query 'type:ticket status<solved group:"Extract" assignee:none'
```

### Action alias

```bash
./bin/zen --account work search --group "Extract" --status open
```

## Ticket metadata

```bash
./bin/zen --account work tickets get 12345
./bin/zen --account work get 12345
```

## Ticket tags

```bash
./bin/zen --account work tickets tags 12345
./bin/zen --account work --json tickets tags 12345
./bin/zen --account work tickets tags 12345 --sort alpha
```

## Ticket thread / content

Read the full ticket:

```bash
./bin/zen --account work tickets content 12345
./bin/zen --account work read 12345
```

Include audits:

```bash
./bin/zen --account work tickets content 12345 --audits
```

Hide private comment bodies in human output:

```bash
./bin/zen --account work tickets content 12345 --redact-private
```

Download attachments while reading:

```bash
./bin/zen --account work tickets content 12345 --download --out-dir ./ticket-12345
```

## Comments only

```bash
./bin/zen --account work tickets comments 12345
```

Include users and inline images:

```bash
./bin/zen --account work tickets comments 12345 \
  --include-users \
  --include-inline-images
```

## Audits only

```bash
./bin/zen --account work tickets audits 12345
```

Filter audit events:

```bash
./bin/zen --account work tickets audits 12345 --filter-event Comment --filter-event Change
```

## Attachments / screenshots

List attachments:

```bash
./bin/zen --account work tickets attachments list 12345
```

List inline screenshots too:

```bash
./bin/zen --account work tickets attachments list 12345 --include-inline-images
```

Download all attachments:

```bash
./bin/zen --account work tickets attachments download 12345 --out-dir ./ticket-12345
```

Download screenshots only:

```bash
./bin/zen --account work tickets attachments download 12345 \
  --include-inline-images \
  --only-images
```

Download a single attachment:

```bash
./bin/zen --account work tickets attachments download 12345 --attachment-id 987654321
```

Download only attachments from one comment:

```bash
./bin/zen --account work tickets attachments download 12345 --comment-id 456789123
```

Action alias:

```bash
./bin/zen --account work download 12345 --include-inline-images --only-images
```

## Ticket browser URL

```bash
./bin/zen --account work tickets url 12345
```

## Safe ticket updates

Move a ticket to another team/group:

```bash
./bin/zen --account work tickets update 12345 --team "Tier 2"
```

Add an internal note only:

```bash
./bin/zen --account work tickets update 12345 \
  --note "Internal note: waiting on a backend fix before replying."
```

Do both in one audit event:

```bash
./bin/zen --account work tickets update 12345 \
  --team "Tier 2" \
  --note "Internal handoff: moving this to Tier 2 for deeper investigation."
```

Read the note from a file:

```bash
./bin/zen --account work tickets update 12345 \
  --team "Tier 2" \
  --note-file ./handoff-note.txt
```

Notes:

- `--team` accepts a numeric group ID or an exact group name match.
- In Zendesk, “team” usually maps to a **group**.
- Notes created by `tickets update` are always private/internal.
- Public replies are intentionally not supported by this command.

## Groups

List groups:

```bash
./bin/zen --account work groups list
```

Get one group:

```bash
./bin/zen --account work groups get 34311003586715
```

List members of a group:

```bash
./bin/zen --account work groups members 34311003586715
./bin/zen --account work groups members 34311003586715 --role agent
```

## Users

Search users:

```bash
./bin/zen --account work users search "Extract Team"
./bin/zen --account work users search karen --role agent
```

Get one user:

```bash
./bin/zen --account work users get 35027712605339
```

List groups for a user:

```bash
./bin/zen --account work users groups 35027712605339
```

## JSON output examples

Search:

```bash
./bin/zen --account work --json tickets search --group "Extract"
```

Read ticket:

```bash
./bin/zen --account work --json tickets content 12345
```

Downloaded attachments:

```bash
./bin/zen --account work --json tickets attachments download 12345 --include-inline-images
```

## Plain TSV output examples

```bash
./bin/zen --account work --plain tickets search --status open
./bin/zen --account work --plain tickets comments 12345
./bin/zen --account work --plain tickets attachments list 12345
```

## Direct credentials mode

Without saved profiles:

```bash
./bin/zen \
  --subdomain acme \
  --email you@example.com \
  --api-token "$ZENDESK_API_TOKEN" \
  tickets search --status open
```

OAuth bearer token import / direct use:

```bash
./bin/zen \
  --subdomain acme \
  --oauth-token "$ZENDESK_OAUTH_TOKEN" \
  tickets get 12345
```

## Notes

- Zendesk “team” workflows usually map to **groups** and/or shared assignee users.
- `tickets update` only sends private/internal notes and does not expose a public reply flag.
- To inspect screenshots embedded inline in comments, use `--include-inline-images`.
- `tickets get` returns metadata only; use `tickets content` or `tickets comments` for the full conversation.
- Search results depend on Zendesk indexing and may lag behind the latest updates.
