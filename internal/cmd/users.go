package cmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/ngutman/zencli/internal/zendeskapi"
)

type UsersCmd struct {
	Search UsersSearchCmd `cmd:"" name:"search" help:"Search users"`
	Get    UsersGetCmd    `cmd:"" name:"get" help:"Get one user"`
	Groups UsersGroupsCmd `cmd:"" name:"groups" help:"List groups for a user"`
}

type UsersSearchCmd struct {
	Query   []string `arg:"" optional:"" name:"query" help:"Search query"`
	Role    string   `name:"role" help:"Optional role filter appended to query"`
	Page    int      `name:"page" help:"Offset page"`
	PerPage int      `name:"per-page" help:"Results per page" default:"100"`
}

type UsersGetCmd struct {
	UserID string `arg:"" name:"user-id" help:"User ID"`
}

type UsersGroupsCmd struct {
	UserID  string `arg:"" name:"user-id" help:"User ID"`
	Page    int    `name:"page" help:"Offset page"`
	PerPage int    `name:"per-page" help:"Results per page" default:"100"`
}

func (c *UsersSearchCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	query := strings.TrimSpace(strings.Join(c.Query, " "))
	if query == "" {
		return usage("empty query")
	}
	if strings.TrimSpace(c.Role) != "" {
		query = query + " role:" + strings.TrimSpace(c.Role)
	}
	resp, err := client.SearchUsers(context.Background(), query, c.Page, c.PerPage)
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
			fmt.Sprintf("%d", user.DefaultGroupID),
		})
	}
	return app.PrintTable([]string{"id", "name", "email", "role", "default_group_id"}, rows)
}

func (c *UsersGetCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	userID, err := parseInt64(c.UserID, "user id")
	if err != nil {
		return err
	}
	resp, err := client.GetUser(context.Background(), userID)
	if err != nil {
		return err
	}
	if app.IsJSON() {
		return app.WriteJSON(resp)
	}
	return app.PrintKeyValues([][2]string{
		{"id", fmt.Sprintf("%d", resp.User.ID)},
		{"name", resp.User.Name},
		{"email", resp.User.Email},
		{"role", resp.User.Role},
		{"organization_id", fmt.Sprintf("%d", resp.User.OrganizationID)},
		{"default_group_id", fmt.Sprintf("%d", resp.User.DefaultGroupID)},
		{"active", fmt.Sprintf("%t", resp.User.Active)},
		{"suspended", fmt.Sprintf("%t", resp.User.Suspended)},
	})
}

func (c *UsersGroupsCmd) Run(app *AppContext, flags *RootFlags) error {
	client, _, err := resolveClient(flags)
	if err != nil {
		return err
	}
	userID, err := parseInt64(c.UserID, "user id")
	if err != nil {
		return err
	}
	resp, err := client.ListUserGroups(context.Background(), userID, zendeskapi.ListOptions{Page: c.Page, PerPage: c.PerPage})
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
			group.Description,
		})
	}
	return app.PrintTable([]string{"id", "name", "default", "description"}, rows)
}
