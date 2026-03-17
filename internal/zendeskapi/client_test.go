package zendeskapi

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetTicketTags(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Fatalf("method = %s, want %s", r.Method, http.MethodGet)
		}
		if r.URL.Path != "/api/v2/tickets/123/tags" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"tags":["billing","refund"]}`)
	}))
	defer server.Close()

	client, err := New(Credentials{BaseURL: server.URL, OAuthToken: "token"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	resp, err := client.GetTicketTags(context.Background(), 123)
	if err != nil {
		t.Fatalf("GetTicketTags() error = %v", err)
	}
	if len(resp.Tags) != 2 || resp.Tags[0] != "billing" || resp.Tags[1] != "refund" {
		t.Fatalf("tags = %#v", resp.Tags)
	}
}

func TestUpdateTicketRejectsPublicCommentWithoutExplicitApproval(t *testing.T) {
	client, err := New(Credentials{BaseURL: "https://example.zendesk.com", OAuthToken: "token"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	_, err = client.UpdateTicket(context.Background(), 123, UpdateTicketRequest{
		Comment: &UpdateTicketComment{Body: "hello", Public: true},
	})
	if err == nil {
		t.Fatal("UpdateTicket() error = nil, want explicit approval failure")
	}
	if got, want := err.Error(), "public ticket comments require explicit approval"; got != want {
		t.Fatalf("UpdateTicket() error = %q, want %q", got, want)
	}
}

func TestUpdateTicketSendsPrivateInternalNoteAndTeam(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Fatalf("method = %s, want %s", r.Method, http.MethodPut)
		}
		if r.URL.Path != "/api/v2/tickets/123" {
			t.Fatalf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json" {
			t.Fatalf("content-type = %q, want application/json", got)
		}
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		var payload struct {
			Ticket struct {
				GroupID int64 `json:"group_id"`
				Comment struct {
					Body   string `json:"body"`
					Public bool   `json:"public"`
				} `json:"comment"`
			} `json:"ticket"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			t.Fatalf("Unmarshal() error = %v", err)
		}
		if payload.Ticket.GroupID != 42 {
			t.Fatalf("group_id = %d, want 42", payload.Ticket.GroupID)
		}
		if payload.Ticket.Comment.Body != "handoff to tier 2" {
			t.Fatalf("comment.body = %q", payload.Ticket.Comment.Body)
		}
		if payload.Ticket.Comment.Public {
			t.Fatal("comment.public = true, want false")
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"ticket":{"id":123,"group_id":42},"audit":{"id":9}}`)
	}))
	defer server.Close()

	client, err := New(Credentials{BaseURL: server.URL, OAuthToken: "token"})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	groupID := int64(42)
	resp, err := client.UpdateTicket(context.Background(), 123, UpdateTicketRequest{
		GroupID: &groupID,
		Comment: &UpdateTicketComment{Body: "handoff to tier 2", Public: false},
	})
	if err != nil {
		t.Fatalf("UpdateTicket() error = %v", err)
	}
	if resp.Ticket.ID != 123 {
		t.Fatalf("ticket.id = %d, want 123", resp.Ticket.ID)
	}
	if resp.Ticket.GroupID != 42 {
		t.Fatalf("ticket.group_id = %d, want 42", resp.Ticket.GroupID)
	}
	if resp.Audit.ID != 9 {
		t.Fatalf("audit.id = %d, want 9", resp.Audit.ID)
	}
}
