package cmd

import "testing"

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
