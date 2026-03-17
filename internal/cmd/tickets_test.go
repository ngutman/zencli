package cmd

import (
	"strings"
	"testing"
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
