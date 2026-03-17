package cmd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/guti/zencli/internal/config"
	"github.com/guti/zencli/internal/zendeskapi"
)

type TicketsCmd struct {
	Search      TicketsSearchCmd      `cmd:"" name:"search" help:"Search tickets"`
	Get         TicketsGetCmd         `cmd:"" name:"get" help:"Get ticket metadata"`
	Content     TicketsContentCmd     `cmd:"" name:"content" aliases:"read" help:"Get ticket metadata, comments, and attachments"`
	Comments    TicketsCommentsCmd    `cmd:"" name:"comments" help:"List ticket comments"`
	Audits      TicketsAuditsCmd      `cmd:"" name:"audits" help:"List ticket audits"`
	Attachments TicketsAttachmentsCmd `cmd:"" name:"attachments" help:"Ticket attachments"`
	URL         TicketsURLCmd         `cmd:"" name:"url" help:"Print ticket browser URL"`
}

type TicketsSearchCmd struct {
	Query         []string `arg:"" optional:"" name:"text" help:"Search text or raw query"`
	Text          []string `name:"text" help:"Free-text terms"`
	Status        []string `name:"status" help:"Ticket status filter (repeatable)"`
	Priority      []string `name:"priority" help:"Ticket priority filter (repeatable)"`
	Type          string   `name:"type" help:"Ticket type filter"`
	Group         string   `name:"group" help:"Group name or ID"`
	Assignee      string   `name:"assignee" help:"Assignee value (me|none|name|email|id)"`
	Requester     string   `name:"requester" help:"Requester value"`
	Organization  string   `name:"organization" help:"Organization value"`
	Tag           []string `name:"tag" help:"Tag filter (repeatable)"`
	CreatedAfter  string   `name:"created-after" help:"Created after date"`
	CreatedBefore string   `name:"created-before" help:"Created before date"`
	UpdatedAfter  string   `name:"updated-after" help:"Updated after date"`
	UpdatedBefore string   `name:"updated-before" help:"Updated before date"`
	SortBy        string   `name:"sort-by" help:"Sort by updated_at|created_at|priority|status|ticket_type"`
	SortOrder     string   `name:"sort-order" help:"Sort order asc|desc" default:"desc"`
	RawQuery      bool     `name:"raw-query" help:"Treat positional args as raw Zendesk search query"`
	Max           int      `name:"max" help:"Max results to emit locally" default:"20"`
	Page          int      `name:"page" help:"Search results page"`
	PerPage       int      `name:"per-page" help:"Results per page" default:"20"`
	Include       string   `name:"include" help:"Sideload users,groups,organizations"`
}

type TicketsGetCmd struct {
	TicketID string `arg:"" name:"ticket-id" help:"Ticket ID"`
}

type TicketsCommentsCmd struct {
	TicketID            string `arg:"" name:"ticket-id" help:"Ticket ID"`
	Sort                string `name:"sort" help:"Cursor sort, e.g. created_at or -created_at"`
	SortOrder           string `name:"sort-order" help:"Offset sort order asc|desc" default:"asc"`
	Page                int    `name:"page" help:"Offset page"`
	PageAfter           string `name:"page-after" help:"Cursor to continue after"`
	PerPage             int    `name:"per-page" help:"Results per page" default:"100"`
	IncludeUsers        bool   `name:"include-users" help:"Sideload users"`
	IncludeInlineImages bool   `name:"include-inline-images" help:"Include inline images as attachments"`
}

type TicketsContentCmd struct {
	TicketID            string `arg:"" name:"ticket-id" help:"Ticket ID"`
	CommentsOnly        bool   `name:"comments-only" help:"Only print comments"`
	Audits              bool   `name:"audits" help:"Include ticket audits"`
	IncludeUsers        bool   `name:"include-users" help:"Sideload users" default:"true"`
	IncludeInlineImages bool   `name:"include-inline-images" help:"Include inline images as attachments" default:"true"`
	Download            bool   `name:"download" help:"Download attachments"`
	OutDir              string `name:"out-dir" help:"Output directory for downloaded attachments"`
	MaxComments         int    `name:"max-comments" help:"Maximum comments to emit" default:"100"`
	MaxAttachments      int    `name:"max-attachments" help:"Maximum attachments to emit/download"`
	RedactPrivate       bool   `name:"redact-private" help:"Hide private comment bodies in human output"`
}

type TicketsAuditsCmd struct {
	TicketID    string   `arg:"" name:"ticket-id" help:"Ticket ID"`
	FilterEvent []string `name:"filter-event" help:"Filter audit event type (repeatable)"`
	Sort        string   `name:"sort" help:"Cursor sort, e.g. created_at or -created_at"`
	SortOrder   string   `name:"sort-order" help:"Offset sort order asc|desc" default:"asc"`
	Page        int      `name:"page" help:"Offset page"`
	PageAfter   string   `name:"page-after" help:"Cursor to continue after"`
	PerPage     int      `name:"per-page" help:"Results per page" default:"100"`
}

type TicketsAttachmentsCmd struct {
	List     TicketsAttachmentsListCmd     `cmd:"" name:"list" help:"List ticket attachments"`
	Download TicketsAttachmentsDownloadCmd `cmd:"" name:"download" help:"Download ticket attachments"`
}

type TicketsAttachmentsListCmd struct {
	TicketID            string `arg:"" name:"ticket-id" help:"Ticket ID"`
	IncludeInlineImages bool   `name:"include-inline-images" help:"Include inline images as attachments"`
}

type TicketsAttachmentsDownloadCmd struct {
	TicketID            string `arg:"" name:"ticket-id" help:"Ticket ID"`
	OutDir              string `name:"out-dir" help:"Output directory"`
	IncludeInlineImages bool   `name:"include-inline-images" help:"Include inline images as attachments"`
	CommentID           string `name:"comment-id" help:"Only download attachments from one comment"`
	AttachmentID        string `name:"attachment-id" help:"Only download one attachment"`
	OnlyImages          bool   `name:"only-images" help:"Only download image attachments"`
	Overwrite           bool   `name:"overwrite" help:"Overwrite existing files"`
}

type TicketsURLCmd struct {
	TicketID string `arg:"" name:"ticket-id" help:"Ticket ID"`
}

func (c *TicketsSearchCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	query := c.compiledQuery()
	if strings.TrimSpace(query) == "" {
		return usage("empty search query")
	}
	include := buildSearchInclude(c.Include)
	if include == "" {
		include = buildSearchInclude("users,groups,organizations")
	}
	resp, err := client.SearchTickets(context.Background(), zendeskapi.SearchTicketsOptions{
		Query:     query,
		Include:   include,
		SortBy:    strings.TrimSpace(c.SortBy),
		SortOrder: strings.TrimSpace(c.SortOrder),
		Page:      c.Page,
		PerPage:   c.PerPage,
	})
	if err != nil {
		return err
	}
	results := resp.Results
	if c.Max > 0 && len(results) > c.Max {
		results = results[:c.Max]
	}
	if app.IsJSON() {
		payload := *resp
		payload.Results = results
		return app.WriteJSON(map[string]any{"query": query, "response": payload})
	}
	rows := make([][]string, 0, len(results))
	for _, ticket := range results {
		rows = append(rows, []string{
			fmt.Sprintf("%d", ticket.ID),
			ticket.Status,
			ticket.Priority,
			ticket.Subject,
			lookupUser(resp.Users, ticket.RequesterID),
			lookupUser(resp.Users, ticket.AssigneeID),
			lookupGroup(resp.Groups, ticket.GroupID),
			ticket.UpdatedAt,
		})
	}
	return app.PrintTable([]string{"id", "status", "priority", "subject", "requester", "assignee", "group", "updated_at"}, rows)
}

func (c *TicketsSearchCmd) compiledQuery() string {
	if c.RawQuery {
		return strings.TrimSpace(strings.Join(c.Query, " "))
	}
	parts := []string{"type:ticket"}
	for _, term := range c.Text {
		if v := strings.TrimSpace(term); v != "" {
			parts = append(parts, v)
		}
	}
	for _, term := range c.Query {
		if v := strings.TrimSpace(term); v != "" {
			parts = append(parts, v)
		}
	}
	for _, value := range c.Status {
		parts = append(parts, "status:"+quoteSearchValue(value))
	}
	for _, value := range c.Priority {
		parts = append(parts, "priority:"+quoteSearchValue(value))
	}
	if v := strings.TrimSpace(c.Type); v != "" {
		parts = append(parts, "ticket_type:"+quoteSearchValue(v))
	}
	if v := strings.TrimSpace(c.Group); v != "" {
		parts = append(parts, "group:"+quoteSearchValue(v))
	}
	if v := strings.TrimSpace(c.Assignee); v != "" {
		parts = append(parts, "assignee:"+quoteSearchValue(v))
	}
	if v := strings.TrimSpace(c.Requester); v != "" {
		parts = append(parts, "requester:"+quoteSearchValue(v))
	}
	if v := strings.TrimSpace(c.Organization); v != "" {
		parts = append(parts, "organization:"+quoteSearchValue(v))
	}
	for _, value := range c.Tag {
		parts = append(parts, "tags:"+quoteSearchValue(value))
	}
	if v := strings.TrimSpace(c.CreatedAfter); v != "" {
		parts = append(parts, "created>"+v)
	}
	if v := strings.TrimSpace(c.CreatedBefore); v != "" {
		parts = append(parts, "created<"+v)
	}
	if v := strings.TrimSpace(c.UpdatedAfter); v != "" {
		parts = append(parts, "updated>"+v)
	}
	if v := strings.TrimSpace(c.UpdatedBefore); v != "" {
		parts = append(parts, "updated<"+v)
	}
	return strings.TrimSpace(strings.Join(parts, " "))
}

func quoteSearchValue(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return v
	}
	if !strings.ContainsAny(v, " \t\n\"") {
		return v
	}
	return "\"" + strings.ReplaceAll(v, "\"", "\\\"") + "\""
}

func (c *TicketsGetCmd) Run(app *AppContext, flags *RootFlags) error {
	client, account, err := resolveClient(flags)
	if err != nil {
		return err
	}
	ticketID, err := parseInt64(c.TicketID, "ticket id")
	if err != nil {
		return err
	}
	resp, err := client.GetTicket(context.Background(), ticketID, buildTicketInclude("users,groups,organizations"))
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(resp)
	}
	baseURL := ""
	if account != nil {
		baseURL = account.BaseURL
	}
	return app.PrintKeyValues([][2]string{
		{"id", fmt.Sprintf("%d", resp.Ticket.ID)},
		{"subject", resp.Ticket.Subject},
		{"status", resp.Ticket.Status},
		{"priority", resp.Ticket.Priority},
		{"type", resp.Ticket.Type},
		{"requester", lookupUser(resp.Users, resp.Ticket.RequesterID)},
		{"assignee", lookupUser(resp.Users, resp.Ticket.AssigneeID)},
		{"group", lookupGroup(resp.Groups, resp.Ticket.GroupID)},
		{"organization", lookupOrganization(resp.Organizations, resp.Ticket.OrganizationID)},
		{"created_at", resp.Ticket.CreatedAt},
		{"updated_at", resp.Ticket.UpdatedAt},
		{"tags", strings.Join(resp.Ticket.Tags, ",")},
		{"browser_url", browserTicketURL(baseURL, resp.Ticket.ID)},
	})
}

func (c *TicketsCommentsCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	ticketID, err := parseInt64(c.TicketID, "ticket id")
	if err != nil {
		return err
	}
	include := ""
	if c.IncludeUsers {
		include = "users"
	}
	resp, err := client.ListComments(context.Background(), ticketID, zendeskapi.ListOptions{
		Page:      c.Page,
		PageAfter: c.PageAfter,
		PerPage:   c.PerPage,
		Sort:      c.Sort,
		SortOrder: c.SortOrder,
		Include:   include,
	}, c.IncludeInlineImages)
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(resp)
	}
	if app.IsPlain() {
		rows := make([][]string, 0, len(resp.Comments))
		for _, comment := range resp.Comments {
			rows = append(rows, []string{
				fmt.Sprintf("%d", comment.ID),
				fmt.Sprintf("%t", comment.Public),
				lookupUser(resp.Users, comment.AuthorID),
				comment.CreatedAt,
				fmt.Sprintf("%d", len(comment.Attachments)),
				commentBody(comment),
			})
		}
		return app.PrintTable([]string{"comment_id", "public", "author", "created_at", "attachments", "body"}, rows)
	}
	for i, comment := range resp.Comments {
		_, _ = fmt.Fprintf(app.Stdout, "--- Comment %d (%s) ---\n", i+1, visibility(comment.Public))
		_, _ = fmt.Fprintf(app.Stdout, "Author: %s\n", lookupUser(resp.Users, comment.AuthorID))
		_, _ = fmt.Fprintf(app.Stdout, "Date: %s\n", comment.CreatedAt)
		_, _ = fmt.Fprintf(app.Stdout, "Body: %s\n", commentBody(comment))
		if len(comment.Attachments) > 0 {
			_, _ = fmt.Fprintln(app.Stdout, "Attachments:")
			for _, attachment := range comment.Attachments {
				_, _ = fmt.Fprintf(app.Stdout, "- %s (%s, %s)\n", attachment.FileName, attachment.ContentType, formatBytes(attachment.Size))
			}
		}
		_, _ = fmt.Fprintln(app.Stdout)
	}
	return nil
}

func (c *TicketsContentCmd) Run(app *AppContext, flags *RootFlags) error {
	client, account, err := resolveClient(flags)
	if err != nil {
		return err
	}
	ticketID, err := parseInt64(c.TicketID, "ticket id")
	if err != nil {
		return err
	}
	include := buildTicketInclude("users,groups,organizations")
	ticketResp, err := client.GetTicket(context.Background(), ticketID, include)
	if err != nil {
		return err
	}
	commentInclude := ""
	if c.IncludeUsers {
		commentInclude = "users"
	}
	commentsResp, err := client.ListComments(context.Background(), ticketID, zendeskapi.ListOptions{
		PerPage: 100,
		Include: commentInclude,
	}, c.IncludeInlineImages)
	if err != nil {
		return err
	}
	comments := commentsResp.Comments
	if c.MaxComments > 0 && len(comments) > c.MaxComments {
		comments = comments[:c.MaxComments]
	}
	attachments := flattenAttachments(comments, c.MaxAttachments)
	var auditsResp *zendeskapi.AuditsResponse
	if c.Audits {
		auditsResp, err = client.ListAudits(context.Background(), ticketID, zendeskapi.ListOptions{PerPage: 100}, nil)
		if err != nil {
			return err
		}
	}
	var downloads []map[string]any
	if c.Download {
		outDir := strings.TrimSpace(c.OutDir)
		if outDir == "" {
			outDir = fmt.Sprintf("ticket-%d", ticketID)
		}
		downloads, err = downloadAttachmentRefs(context.Background(), client, outDir, attachments, false)
		if err != nil {
			return err
		}
	}
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{
			"ticket":        ticketResp.Ticket,
			"users":         mergeUsers(ticketResp.Users, commentsResp.Users),
			"groups":        ticketResp.Groups,
			"organizations": ticketResp.Organizations,
			"comments":      comments,
			"attachments":   attachments,
			"downloads":     downloads,
			"audits":        auditsResp,
		})
	}
	if app.IsPlain() {
		rows := make([][]string, 0, len(comments))
		users := mergeUsers(ticketResp.Users, commentsResp.Users)
		for _, comment := range comments {
			body := commentBody(comment)
			if c.RedactPrivate && !comment.Public {
				body = "[private comment hidden]"
			}
			rows = append(rows, []string{
				fmt.Sprintf("%d", comment.ID),
				visibility(comment.Public),
				lookupUser(users, comment.AuthorID),
				comment.CreatedAt,
				fmt.Sprintf("%d", len(comment.Attachments)),
				body,
			})
		}
		return app.PrintTable([]string{"comment_id", "visibility", "author", "created_at", "attachments", "body"}, rows)
	}
	users := mergeUsers(ticketResp.Users, commentsResp.Users)
	if !c.CommentsOnly {
		_, _ = fmt.Fprintf(app.Stdout, "#%d  %s  %s\n", ticketResp.Ticket.ID, ticketResp.Ticket.Status, ticketResp.Ticket.Priority)
		_, _ = fmt.Fprintf(app.Stdout, "Subject: %s\n", ticketResp.Ticket.Subject)
		_, _ = fmt.Fprintf(app.Stdout, "Requester: %s\n", lookupUser(users, ticketResp.Ticket.RequesterID))
		_, _ = fmt.Fprintf(app.Stdout, "Assignee: %s\n", lookupUser(users, ticketResp.Ticket.AssigneeID))
		_, _ = fmt.Fprintf(app.Stdout, "Group: %s\n", lookupGroup(ticketResp.Groups, ticketResp.Ticket.GroupID))
		_, _ = fmt.Fprintf(app.Stdout, "Updated: %s\n", ticketResp.Ticket.UpdatedAt)
		_, _ = fmt.Fprintf(app.Stdout, "Tags: %s\n", strings.Join(ticketResp.Ticket.Tags, ", "))
		if account != nil {
			_, _ = fmt.Fprintf(app.Stdout, "URL: %s\n", browserTicketURL(account.BaseURL, ticketResp.Ticket.ID))
		}
		_, _ = fmt.Fprintln(app.Stdout)
	}
	for i, comment := range comments {
		_, _ = fmt.Fprintf(app.Stdout, "--- Comment %d (%s) ---\n", i+1, visibility(comment.Public))
		_, _ = fmt.Fprintf(app.Stdout, "Author: %s\n", lookupUser(users, comment.AuthorID))
		_, _ = fmt.Fprintf(app.Stdout, "Date: %s\n", comment.CreatedAt)
		body := commentBody(comment)
		if c.RedactPrivate && !comment.Public {
			body = "[private comment hidden]"
		}
		_, _ = fmt.Fprintf(app.Stdout, "Body: %s\n", body)
		if len(comment.Attachments) > 0 {
			_, _ = fmt.Fprintln(app.Stdout, "Attachments:")
			for _, attachment := range comment.Attachments {
				_, _ = fmt.Fprintf(app.Stdout, "- %s (%s, %s)\n", attachment.FileName, attachment.ContentType, formatBytes(attachment.Size))
			}
		}
		_, _ = fmt.Fprintln(app.Stdout)
	}
	if len(downloads) > 0 {
		_, _ = fmt.Fprintln(app.Stdout, "Downloaded:")
		for _, item := range downloads {
			_, _ = fmt.Fprintf(app.Stdout, "- %s\n", item["path"])
		}
		_, _ = fmt.Fprintln(app.Stdout)
	}
	if auditsResp != nil {
		_, _ = fmt.Fprintln(app.Stdout, "Audits:")
		for _, audit := range auditsResp.Audits {
			_, _ = fmt.Fprintf(app.Stdout, "- %s  %s  %s\n", audit.CreatedAt, lookupUser(users, audit.AuthorID), eventSummary(audit.Events))
		}
	}
	return nil
}

func (c *TicketsAuditsCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	ticketID, err := parseInt64(c.TicketID, "ticket id")
	if err != nil {
		return err
	}
	resp, err := client.ListAudits(context.Background(), ticketID, zendeskapi.ListOptions{
		Page:      c.Page,
		PageAfter: c.PageAfter,
		PerPage:   c.PerPage,
		Sort:      c.Sort,
		SortOrder: c.SortOrder,
	}, c.FilterEvent)
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(resp)
	}
	if app.IsPlain() {
		rows := make([][]string, 0, len(resp.Audits))
		for _, audit := range resp.Audits {
			rows = append(rows, []string{
				fmt.Sprintf("%d", audit.ID),
				lookupUser(resp.Users, audit.AuthorID),
				audit.CreatedAt,
				eventSummary(audit.Events),
			})
		}
		return app.PrintTable([]string{"audit_id", "author", "created_at", "events"}, rows)
	}
	for _, audit := range resp.Audits {
		_, _ = fmt.Fprintf(app.Stdout, "%s\t%s\t%s\n", audit.CreatedAt, lookupUser(resp.Users, audit.AuthorID), eventSummary(audit.Events))
	}
	return nil
}

func (c *TicketsAttachmentsListCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	ticketID, err := parseInt64(c.TicketID, "ticket id")
	if err != nil {
		return err
	}
	resp, err := client.ListComments(context.Background(), ticketID, zendeskapi.ListOptions{PerPage: 100}, c.IncludeInlineImages)
	if err != nil {
		return err
	}
	attachments := flattenAttachments(resp.Comments, 0)
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"attachments": attachments})
	}
	rows := make([][]string, 0, len(attachments))
	for _, item := range attachments {
		rows = append(rows, []string{
			fmt.Sprintf("%d", item.Attachment.ID),
			fmt.Sprintf("%d", item.CommentID),
			item.Attachment.FileName,
			item.Attachment.ContentType,
			formatBytes(item.Attachment.Size),
			fmt.Sprintf("%t", item.Attachment.Inline),
			item.Attachment.ContentURL,
		})
	}
	return app.PrintTable([]string{"attachment_id", "comment_id", "file_name", "content_type", "size", "inline", "url"}, rows)
}

func (c *TicketsAttachmentsDownloadCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	ticketID, err := parseInt64(c.TicketID, "ticket id")
	if err != nil {
		return err
	}
	resp, err := client.ListComments(context.Background(), ticketID, zendeskapi.ListOptions{PerPage: 100}, c.IncludeInlineImages)
	if err != nil {
		return err
	}
	items := flattenAttachments(resp.Comments, 0)
	if strings.TrimSpace(c.CommentID) != "" {
		commentID, err := parseInt64(c.CommentID, "comment id")
		if err != nil {
			return err
		}
		filtered := items[:0]
		for _, item := range items {
			if item.CommentID == commentID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	if strings.TrimSpace(c.AttachmentID) != "" {
		attachmentID, err := parseInt64(c.AttachmentID, "attachment id")
		if err != nil {
			return err
		}
		filtered := items[:0]
		for _, item := range items {
			if item.Attachment.ID == attachmentID {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	if c.OnlyImages {
		filtered := items[:0]
		for _, item := range items {
			if strings.HasPrefix(strings.ToLower(item.Attachment.ContentType), "image/") {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}
	outDir := strings.TrimSpace(c.OutDir)
	if outDir == "" {
		outDir = fmt.Sprintf("ticket-%d", ticketID)
	}
	downloads, err := downloadAttachmentRefs(context.Background(), client, outDir, items, c.Overwrite)
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(map[string]any{"downloads": downloads})
	}
	rows := make([][]string, 0, len(downloads))
	for _, item := range downloads {
		rows = append(rows, []string{
			fmt.Sprintf("%v", item["attachment_id"]),
			fmt.Sprintf("%v", item["comment_id"]),
			fmt.Sprintf("%v", item["file_name"]),
			fmt.Sprintf("%v", item["path"]),
		})
	}
	return app.PrintTable([]string{"attachment_id", "comment_id", "file_name", "path"}, rows)
}

func (c *TicketsURLCmd) Run(app *AppContext, flags *RootFlags) error {
	ticketID, err := parseInt64(c.TicketID, "ticket id")
	if err != nil {
		return err
	}
	baseURL := ""
	if strings.TrimSpace(flags.Subdomain) != "" {
		baseURL = "https://" + config.NormalizeSubdomain(flags.Subdomain) + ".zendesk.com"
	} else {
		accounts, err := config.LoadAccounts()
		if err == nil {
			if account, err := accounts.Resolve(flags.Account); err == nil {
				baseURL = account.BaseURL
			}
		}
	}
	url := browserTicketURL(baseURL, ticketID)
	if url == "" {
		return usage("cannot determine browser URL without saved account or --subdomain")
	}
	_, err = fmt.Fprintln(app.Stdout, url)
	return err
}

func visibility(public bool) string {
	if public {
		return "public"
	}
	return "private"
}

func mergeUsers(a, b []zendeskapi.User) []zendeskapi.User {
	seen := map[int64]zendeskapi.User{}
	for _, item := range a {
		seen[item.ID] = item
	}
	for _, item := range b {
		seen[item.ID] = item
	}
	items := make([]zendeskapi.User, 0, len(seen))
	for _, item := range seen {
		items = append(items, item)
	}
	sort.Slice(items, func(i, j int) bool { return items[i].ID < items[j].ID })
	return items
}

func eventSummary(events []map[string]any) string {
	parts := make([]string, 0, len(events))
	for _, event := range events {
		if typ, ok := event["type"].(string); ok && typ != "" {
			parts = append(parts, typ)
		}
	}
	return strings.Join(parts, ",")
}

func downloadAttachmentRefs(ctx context.Context, client *zendeskapi.Client, outDir string, items []attachmentRef, overwrite bool) ([]map[string]any, error) {
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return nil, err
	}
	results := make([]map[string]any, 0, len(items))
	for _, item := range items {
		name := fmt.Sprintf("%04d-%d-%s", item.Index, item.Attachment.ID, safeFilename(item.Attachment.FileName))
		target := uniquePath(filepath.Join(outDir, name), overwrite)
		f, err := os.Create(target)
		if err != nil {
			return nil, err
		}
		size, err := client.DownloadAttachment(ctx, item.Attachment.ContentURL, f)
		closeErr := f.Close()
		if err != nil {
			return nil, err
		}
		if closeErr != nil {
			return nil, closeErr
		}
		results = append(results, map[string]any{
			"attachment_id": item.Attachment.ID,
			"comment_id":    item.CommentID,
			"file_name":     item.Attachment.FileName,
			"content_type":  item.Attachment.ContentType,
			"path":          target,
			"size":          size,
		})
	}
	return results, nil
}
