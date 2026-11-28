package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/ngutman/zencli/internal/zendeskapi"
)

func TestTicketsSearchCompiledQuery(t *testing.T) {
	cmd := TicketsSearchCmd{
		Query:        []string{"refund"},
		Status:       []string{"open"},
		Group:        "Tier 2",
		Assignee:     "none",
		Tag:          []string{"billing"},
		UpdatedAfter: "2026-03-01",
		SortOrder:    "desc",
	}
	got := cmd.compiledQuery()
	want := `type:ticket refund status:open group:"Tier 2" assignee:none tags:billing updated>2026-03-01`
	if got != want {
		t.Fatalf("compiledQuery() = %q, want %q", got, want)
	}
}

func TestTicketsSearchCompiledRawQuery(t *testing.T) {
	cmd := TicketsSearchCmd{RawQuery: true, Query: []string{"type:ticket", "status:open"}}
	if got := cmd.compiledQuery(); got != "type:ticket status:open" {
		t.Fatalf("compiledQuery(raw) = %q", got)
	}
}

func TestOrderedTicketTagsAlpha(t *testing.T) {
	got, err := orderedTicketTags([]string{"refund", "billing", "enterprise"}, "alpha")
	if err != nil {
		t.Fatalf("orderedTicketTags() error = %v", err)
	}
	want := []string{"billing", "enterprise", "refund"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Fatalf("orderedTicketTags(alpha) = %v, want %v", got, want)
	}
}

func TestOrderedTicketTagsRejectsInvalidSort(t *testing.T) {
	_, err := orderedTicketTags([]string{"billing"}, "weird")
	if err == nil {
		t.Fatal("orderedTicketTags() error = nil, want invalid sort")
	}
	if !strings.Contains(err.Error(), "invalid --sort") {
		t.Fatalf("orderedTicketTags() error = %q", err)
	}
}

func TestLoadTicketUpdateNoteRejectsConflictingSources(t *testing.T) {
	_, err := loadTicketUpdateNote("hello", "note.txt")
	if err == nil {
		t.Fatal("loadTicketUpdateNote() error = nil, want conflict")
	}
	if !strings.Contains(err.Error(), "pass only one of --note or --note-file") {
		t.Fatalf("loadTicketUpdateNote() error = %q", err)
	}
}

func TestRedactPrivateComments(t *testing.T) {
	original := []zendeskapi.Comment{
		{
			ID:        1,
			Public:    true,
			Body:      "public body",
			PlainBody: "public plain",
			HTMLBody:  "<p>public html</p>",
		},
		{
			ID:        2,
			Public:    false,
			Body:      "secret internal note",
			PlainBody: "secret plain note",
			HTMLBody:  "<p>secret html note</p>",
		},
	}

	got := redactPrivateComments(original)
	if got[0].Body != "public body" || got[0].PlainBody != "public plain" || got[0].HTMLBody != "<p>public html</p>" {
		t.Fatalf("public comment modified: %+v", got[0])
	}
	if got[1].Body != redactedPrivateCommentBody || got[1].PlainBody != redactedPrivateCommentBody || got[1].HTMLBody != "" {
		t.Fatalf("private comment not fully redacted: %+v", got[1])
	}
	if original[1].Body != "secret internal note" {
		t.Fatalf("original slice mutated: %+v", original[1])
	}

	rawJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if strings.Contains(string(rawJSON), "secret") {
		t.Fatalf("redacted JSON leaked private comment content: %s", string(rawJSON))
	}
}
