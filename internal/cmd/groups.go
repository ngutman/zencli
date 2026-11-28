package cmd

import (
	"context"
	"fmt"

	"github.com/ngutman/zencli/internal/zendeskapi"
)

type GroupsCmd struct {
	List    GroupsListCmd    `cmd:"" name:"list" aliases:"ls" help:"List groups"`
	Get     GroupsGetCmd     `cmd:"" name:"get" help:"Get one group"`
	Members GroupsMembersCmd `cmd:"" name:"members" help:"List users in a group"`
}

type GroupsListCmd struct {
	Page    int    `name:"page" help:"Offset page"`
	PerPage int    `name:"per-page" help:"Results per page" default:"100"`
	Sort    string `name:"sort" help:"Cursor sort, e.g. name or -name"`
}

type GroupsGetCmd struct {
	GroupID string `arg:"" name:"group-id" help:"Group ID"`
}

type GroupsMembersCmd struct {
	GroupID string `arg:"" name:"group-id" help:"Group ID"`
	Role    string `name:"role" help:"Filter by role"`
	Page    int    `name:"page" help:"Offset page"`
	PerPage int    `name:"per-page" help:"Results per page" default:"100"`
}

func (c *GroupsListCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	resp, err := client.ListGroups(context.Background(), zendeskapi.ListOptions{Page: c.Page, PerPage: c.PerPage, Sort: c.Sort})
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(resp)
	}
	rows := make([][]string, 0, len(resp.Groups))
	for _, group := range resp.Groups {
		rows = append(rows, []string{
			fmt.Sprintf("%d", group.ID),
			group.Name,
			fmt.Sprintf("%t", group.Default),
			fmt.Sprintf("%t", group.IsPublic),
			group.Description,
		})
	}
	return app.PrintTable([]string{"id", "name", "default", "public", "description"}, rows)
}

func (c *GroupsGetCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	groupID, err := parseInt64(c.GroupID, "group id")
	if err != nil {
		return err
	}
	resp, err := client.GetGroup(context.Background(), groupID)
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(resp)
	}
	return app.PrintKeyValues([][2]string{
		{"id", fmt.Sprintf("%d", resp.Group.ID)},
		{"name", resp.Group.Name},
		{"description", resp.Group.Description},
		{"default", fmt.Sprintf("%t", resp.Group.Default)},
		{"public", fmt.Sprintf("%t", resp.Group.IsPublic)},
		{"deleted", fmt.Sprintf("%t", resp.Group.Deleted)},
		{"created_at", resp.Group.CreatedAt},
		{"updated_at", resp.Group.UpdatedAt},
	})
}

func (c *GroupsMembersCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	groupID, err := parseInt64(c.GroupID, "group id")
	if err != nil {
		return err
	}
	resp, err := client.ListGroupUsers(context.Background(), groupID, zendeskapi.ListOptions{Page: c.Page, PerPage: c.PerPage}, c.Role)
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(resp)
	}
	rows := make([][]string, 0, len(resp.Users))
	for _, user := range resp.Users {
		rows = append(rows, []string{
			fmt.Sprintf("%d", user.ID),
			user.Name,
			user.Email,
			user.Role,
		})
	}
	return app.PrintTable([]string{"id", "name", "email", "role"}, rows)
}
