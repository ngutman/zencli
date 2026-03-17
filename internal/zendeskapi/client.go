package zendeskapi

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"
)

type Credentials struct {
	BaseURL    string
	Email      string
	APIToken   string
	OAuthToken string
}

type Client struct {
	baseURL    string
	baseHost   string
	http       *http.Client
	email      string
	apiToken   string
	oauthToken string
	userAgent  string
}

type Error struct {
	Status      int
	Message     string
	Description string
	RetryAfter  string
}

func (e *Error) Error() string {
	parts := make([]string, 0, 3)
	if e.Status > 0 {
		parts = append(parts, fmt.Sprintf("zendesk api error (%d)", e.Status))
	} else {
		parts = append(parts, "zendesk api error")
	}
	if e.Message != "" {
		parts = append(parts, e.Message)
	}
	if e.Description != "" {
		parts = append(parts, e.Description)
	}
	return strings.Join(parts, ": ")
}

type User struct {
	ID             int64      `json:"id"`
	Name           string     `json:"name"`
	Email          string     `json:"email,omitempty"`
	Role           string     `json:"role,omitempty"`
	DefaultGroupID int64      `json:"default_group_id,omitempty"`
	OrganizationID int64      `json:"organization_id,omitempty"`
	Active         bool       `json:"active,omitempty"`
	Suspended      bool       `json:"suspended,omitempty"`
	URL            string     `json:"url,omitempty"`
	Photo          Attachment `json:"photo,omitempty"`
}

type Group struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Default     bool   `json:"default,omitempty"`
	Deleted     bool   `json:"deleted,omitempty"`
	IsPublic    bool   `json:"is_public,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	URL         string `json:"url,omitempty"`
}

type Organization struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

type Ticket struct {
	ID             int64    `json:"id"`
	Subject        string   `json:"subject"`
	Status         string   `json:"status,omitempty"`
	Priority       string   `json:"priority,omitempty"`
	Type           string   `json:"type,omitempty"`
	Description    string   `json:"description,omitempty"`
	RequesterID    int64    `json:"requester_id,omitempty"`
	AssigneeID     int64    `json:"assignee_id,omitempty"`
	GroupID        int64    `json:"group_id,omitempty"`
	OrganizationID int64    `json:"organization_id,omitempty"`
	Tags           []string `json:"tags,omitempty"`
	CreatedAt      string   `json:"created_at,omitempty"`
	UpdatedAt      string   `json:"updated_at,omitempty"`
	URL            string   `json:"url,omitempty"`
	ResultType     string   `json:"result_type,omitempty"`
}

type Attachment struct {
	ID                    int64        `json:"id"`
	FileName              string       `json:"file_name"`
	ContentType           string       `json:"content_type,omitempty"`
	ContentURL            string       `json:"content_url,omitempty"`
	Size                  int64        `json:"size,omitempty"`
	Inline                bool         `json:"inline,omitempty"`
	Deleted               bool         `json:"deleted,omitempty"`
	Width                 *int64       `json:"width,omitempty"`
	Height                *int64       `json:"height,omitempty"`
	Thumbnails            []Attachment `json:"thumbnails,omitempty"`
	MalwareScanResult     string       `json:"malware_scan_result,omitempty"`
	MalwareAccessOverride bool         `json:"malware_access_override,omitempty"`
}

type Comment struct {
	ID          int64          `json:"id"`
	AuthorID    int64          `json:"author_id,omitempty"`
	Body        string         `json:"body,omitempty"`
	HTMLBody    string         `json:"html_body,omitempty"`
	PlainBody   string         `json:"plain_body,omitempty"`
	Public      bool           `json:"public"`
	CreatedAt   string         `json:"created_at,omitempty"`
	Attachments []Attachment   `json:"attachments,omitempty"`
	Metadata    map[string]any `json:"metadata,omitempty"`
	Via         map[string]any `json:"via,omitempty"`
}

type Audit struct {
	ID        int64            `json:"id"`
	AuthorID  int64            `json:"author_id,omitempty"`
	CreatedAt string           `json:"created_at,omitempty"`
	Events    []map[string]any `json:"events,omitempty"`
	Metadata  map[string]any   `json:"metadata,omitempty"`
	Via       map[string]any   `json:"via,omitempty"`
}

type CursorMeta struct {
	HasMore      bool   `json:"has_more,omitempty"`
	AfterCursor  string `json:"after_cursor,omitempty"`
	BeforeCursor string `json:"before_cursor,omitempty"`
}

type CursorLinks struct {
	Next string `json:"next,omitempty"`
	Prev string `json:"prev,omitempty"`
}

type SearchResponse struct {
	Count         int            `json:"count,omitempty"`
	NextPage      string         `json:"next_page,omitempty"`
	PreviousPage  string         `json:"previous_page,omitempty"`
	Results       []Ticket       `json:"results,omitempty"`
	Users         []User         `json:"users,omitempty"`
	Groups        []Group        `json:"groups,omitempty"`
	Organizations []Organization `json:"organizations,omitempty"`
}

type TicketShowResponse struct {
	Ticket        Ticket         `json:"ticket"`
	Users         []User         `json:"users,omitempty"`
	Groups        []Group        `json:"groups,omitempty"`
	Organizations []Organization `json:"organizations,omitempty"`
}

type TagsResponse struct {
	Tags []string `json:"tags,omitempty"`
}

type UpdateTicketComment struct {
	Body        string `json:"body,omitempty"`
	HTMLBody    string `json:"html_body,omitempty"`
	Public      bool   `json:"public"`
	AllowPublic bool   `json:"-"`
}

type UpdateTicketRequest struct {
	GroupID *int64               `json:"group_id,omitempty"`
	Comment *UpdateTicketComment `json:"comment,omitempty"`
}

type TicketUpdateResponse struct {
	Ticket Ticket `json:"ticket"`
	Audit  Audit  `json:"audit,omitempty"`
}

type CommentsResponse struct {
	Comments     []Comment    `json:"comments,omitempty"`
	Users        []User       `json:"users,omitempty"`
	NextPage     string       `json:"next_page,omitempty"`
	PreviousPage string       `json:"previous_page,omitempty"`
	Meta         *CursorMeta  `json:"meta,omitempty"`
	Links        *CursorLinks `json:"links,omitempty"`
}

type AuditsResponse struct {
	Audits       []Audit      `json:"audits,omitempty"`
	Users        []User       `json:"users,omitempty"`
	NextPage     string       `json:"next_page,omitempty"`
	PreviousPage string       `json:"previous_page,omitempty"`
	Meta         *CursorMeta  `json:"meta,omitempty"`
	Links        *CursorLinks `json:"links,omitempty"`
}

type GroupsResponse struct {
	Groups       []Group      `json:"groups,omitempty"`
	Users        []User       `json:"users,omitempty"`
	NextPage     string       `json:"next_page,omitempty"`
	PreviousPage string       `json:"previous_page,omitempty"`
	Meta         *CursorMeta  `json:"meta,omitempty"`
	Links        *CursorLinks `json:"links,omitempty"`
}

type GroupResponse struct {
	Group Group `json:"group"`
}

type UsersResponse struct {
	Users        []User       `json:"users,omitempty"`
	NextPage     string       `json:"next_page,omitempty"`
	PreviousPage string       `json:"previous_page,omitempty"`
	Count        int          `json:"count,omitempty"`
	Meta         *CursorMeta  `json:"meta,omitempty"`
	Links        *CursorLinks `json:"links,omitempty"`
}

type UserResponse struct {
	User              User   `json:"user"`
	AuthenticityToken string `json:"authenticity_token,omitempty"`
}

type SearchTicketsOptions struct {
	Query     string
	Include   string
	SortBy    string
	SortOrder string
	Page      int
	PerPage   int
}

type ListOptions struct {
	Page      int
	PerPage   int
	PageAfter string
	Sort      string
	SortOrder string
	Include   string
}

func New(credentials Credentials) (*Client, error) {
	baseURL := strings.TrimSpace(credentials.BaseURL)
	if baseURL == "" {
		return nil, errors.New("missing Zendesk base URL")
	}
	baseURL = strings.TrimSuffix(baseURL, "/")
	parsed, err := url.Parse(baseURL)
	if err != nil {
		return nil, fmt.Errorf("parse base URL: %w", err)
	}
	if parsed.Scheme == "" {
		parsed.Scheme = "https"
	}
	if parsed.Host == "" {
		return nil, errors.New("invalid Zendesk base URL")
	}
	baseURL = parsed.String()
	return &Client{
		baseURL:    strings.TrimSuffix(baseURL, "/"),
		baseHost:   parsed.Host,
		http:       &http.Client{Timeout: 30 * time.Second},
		email:      strings.TrimSpace(credentials.Email),
		apiToken:   strings.TrimSpace(credentials.APIToken),
		oauthToken: strings.TrimSpace(credentials.OAuthToken),
		userAgent:  "zencli/dev",
	}, nil
}

func (c *Client) SearchTickets(ctx context.Context, opts SearchTicketsOptions) (*SearchResponse, error) {
	query := url.Values{}
	query.Set("query", opts.Query)
	if opts.Include != "" {
		query.Set("include", opts.Include)
	}
	if opts.SortBy != "" {
		query.Set("sort_by", opts.SortBy)
	}
	if opts.SortOrder != "" {
		query.Set("sort_order", opts.SortOrder)
	}
	if opts.Page > 0 {
		query.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		query.Set("per_page", strconv.Itoa(opts.PerPage))
	}
	var resp SearchResponse
	if err := c.getJSON(ctx, "/api/v2/search", query, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetTicket(ctx context.Context, ticketID int64, include string) (*TicketShowResponse, error) {
	query := url.Values{}
	if include != "" {
		query.Set("include", include)
	}
	var resp TicketShowResponse
	if err := c.getJSON(ctx, "/api/v2/tickets/"+strconv.FormatInt(ticketID, 10), query, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetTicketTags(ctx context.Context, ticketID int64) (*TagsResponse, error) {
	var resp TagsResponse
	if err := c.getJSON(ctx, "/api/v2/tickets/"+strconv.FormatInt(ticketID, 10)+"/tags", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) UpdateTicket(ctx context.Context, ticketID int64, update UpdateTicketRequest) (*TicketUpdateResponse, error) {
	if err := validateUpdateTicketRequest(update); err != nil {
		return nil, err
	}
	body, err := json.Marshal(map[string]any{"ticket": update})
	if err != nil {
		return nil, err
	}
	req, err := c.newRequest(ctx, http.MethodPut, "/api/v2/tickets/"+strconv.FormatInt(ticketID, 10), nil, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	var resp TicketUpdateResponse
	if err := c.doJSON(req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListComments(ctx context.Context, ticketID int64, opts ListOptions, includeInlineImages bool) (*CommentsResponse, error) {
	query := buildListQuery(opts)
	if includeInlineImages {
		query.Set("include_inline_images", "true")
	}
	var resp CommentsResponse
	if err := c.getJSON(ctx, "/api/v2/tickets/"+strconv.FormatInt(ticketID, 10)+"/comments", query, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListAudits(ctx context.Context, ticketID int64, opts ListOptions, filterEvents []string) (*AuditsResponse, error) {
	query := buildListQuery(opts)
	for _, item := range filterEvents {
		if v := strings.TrimSpace(item); v != "" {
			query.Add("filter_events[]", v)
		}
	}
	var resp AuditsResponse
	if err := c.getJSON(ctx, "/api/v2/tickets/"+strconv.FormatInt(ticketID, 10)+"/audits", query, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetCurrentUser(ctx context.Context) (*UserResponse, error) {
	var resp UserResponse
	if err := c.getJSON(ctx, "/api/v2/users/me", nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListGroups(ctx context.Context, opts ListOptions) (*GroupsResponse, error) {
	var resp GroupsResponse
	if err := c.getJSON(ctx, "/api/v2/groups", buildListQuery(opts), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetGroup(ctx context.Context, groupID int64) (*GroupResponse, error) {
	var resp GroupResponse
	if err := c.getJSON(ctx, "/api/v2/groups/"+strconv.FormatInt(groupID, 10), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListGroupUsers(ctx context.Context, groupID int64, opts ListOptions, role string) (*UsersResponse, error) {
	query := buildListQuery(opts)
	if strings.TrimSpace(role) != "" {
		query.Set("role", strings.TrimSpace(role))
	}
	var resp UsersResponse
	if err := c.getJSON(ctx, "/api/v2/groups/"+strconv.FormatInt(groupID, 10)+"/users", query, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) SearchUsers(ctx context.Context, queryText string, page, perPage int) (*UsersResponse, error) {
	query := url.Values{}
	if strings.TrimSpace(queryText) != "" {
		query.Set("query", strings.TrimSpace(queryText))
	}
	if page > 0 {
		query.Set("page", strconv.Itoa(page))
	}
	if perPage > 0 {
		query.Set("per_page", strconv.Itoa(perPage))
	}
	var resp UsersResponse
	if err := c.getJSON(ctx, "/api/v2/users/search", query, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) GetUser(ctx context.Context, userID int64) (*UserResponse, error) {
	var resp UserResponse
	if err := c.getJSON(ctx, "/api/v2/users/"+strconv.FormatInt(userID, 10), nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) ListUserGroups(ctx context.Context, userID int64, opts ListOptions) (*GroupsResponse, error) {
	var resp GroupsResponse
	if err := c.getJSON(ctx, "/api/v2/users/"+strconv.FormatInt(userID, 10)+"/groups", buildListQuery(opts), &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

func (c *Client) DownloadAttachment(ctx context.Context, rawURL string, dst io.Writer) (int64, error) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return 0, err
	}
	if !parsed.IsAbs() {
		return 0, fmt.Errorf("attachment URL must be absolute: %q", rawURL)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, err
	}
	req.Header.Set("User-Agent", c.userAgent)
	if sameHost(c.baseHost, parsed.Host) {
		c.addAuth(req)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		apiErr := &Error{Status: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		apiErr.Description = strings.TrimSpace(string(body))
		return 0, apiErr
	}
	return io.Copy(dst, resp.Body)
}

func validateUpdateTicketRequest(update UpdateTicketRequest) error {
	if update.GroupID == nil && update.Comment == nil {
		return errors.New("empty ticket update")
	}
	if update.Comment == nil {
		return nil
	}
	comment := update.Comment
	if strings.TrimSpace(comment.Body) == "" && strings.TrimSpace(comment.HTMLBody) == "" {
		return errors.New("ticket comment body is required")
	}
	if comment.Public && !comment.AllowPublic {
		return errors.New("public ticket comments require explicit approval")
	}
	return nil
}

func buildListQuery(opts ListOptions) url.Values {
	query := url.Values{}
	if opts.Include != "" {
		query.Set("include", opts.Include)
	}
	if opts.PageAfter != "" {
		query.Set("page[after]", opts.PageAfter)
		if opts.PerPage > 0 {
			query.Set("page[size]", strconv.Itoa(opts.PerPage))
		}
		if opts.Sort != "" {
			query.Set("sort", opts.Sort)
		}
		return query
	}
	if opts.Page > 0 {
		query.Set("page", strconv.Itoa(opts.Page))
	}
	if opts.PerPage > 0 {
		query.Set("per_page", strconv.Itoa(opts.PerPage))
	}
	if opts.Sort != "" {
		query.Set("sort", opts.Sort)
	}
	if opts.SortOrder != "" {
		query.Set("sort_order", opts.SortOrder)
	}
	return query
}

func (c *Client) getJSON(ctx context.Context, apiPath string, query url.Values, dest any) error {
	req, err := c.newRequest(ctx, http.MethodGet, apiPath, query, nil)
	if err != nil {
		return err
	}
	return c.doJSON(req, dest)
}

func (c *Client) doJSON(req *http.Request, dest any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode >= 400 {
		return decodeError(resp)
	}
	if dest == nil {
		_, _ = io.Copy(io.Discard, resp.Body)
		return nil
	}
	return json.NewDecoder(resp.Body).Decode(dest)
}

func (c *Client) newRequest(ctx context.Context, method, apiPath string, query url.Values, body io.Reader) (*http.Request, error) {
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return nil, err
	}
	u.Path = path.Join(u.Path, apiPath)
	u.RawQuery = query.Encode()
	req, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", c.userAgent)
	c.addAuth(req)
	return req, nil
}

func (c *Client) addAuth(req *http.Request) {
	if c.oauthToken != "" {
		req.Header.Set("Authorization", "Bearer "+c.oauthToken)
		return
	}
	if c.email == "" || c.apiToken == "" {
		return
	}
	creds := c.email + "/token:" + c.apiToken
	req.Header.Set("Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(creds)))
}

func decodeError(resp *http.Response) error {
	defer func() { _, _ = io.Copy(io.Discard, resp.Body) }()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	apiErr := &Error{Status: resp.StatusCode, RetryAfter: resp.Header.Get("Retry-After")}
	var payload struct {
		Error       string `json:"error"`
		Description string `json:"description"`
		Details     string `json:"details"`
	}
	if err := json.Unmarshal(body, &payload); err == nil {
		apiErr.Message = strings.TrimSpace(payload.Error)
		apiErr.Description = strings.TrimSpace(firstNonEmpty(payload.Description, payload.Details))
	}
	if apiErr.Message == "" && apiErr.Description == "" {
		apiErr.Description = strings.TrimSpace(string(body))
	}
	if apiErr.Message == "" {
		apiErr.Message = http.StatusText(resp.StatusCode)
	}
	return apiErr
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" {
			return value
		}
	}
	return ""
}

func sameHost(a, b string) bool {
	return strings.EqualFold(strings.TrimSpace(a), strings.TrimSpace(b))
}
