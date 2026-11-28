package cmd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/alecthomas/kong"

	"github.com/ngutman/zencli/internal/outfmt"
	"github.com/ngutman/zencli/internal/zendeskapi"
)

var (
	version = "dev"
	commit  = ""
)

type RootFlags struct {
	Color      string `help:"Color output: auto|always|never" default:"auto" env:"ZEN_COLOR"`
	JSON       bool   `help:"Output JSON to stdout" env:"ZEN_JSON" short:"j"`
	Plain      bool   `help:"Output stable TSV to stdout" env:"ZEN_PLAIN" short:"p"`
	Account    string `help:"Saved account/profile name" env:"ZEN_ACCOUNT" short:"a"`
	Subdomain  string `help:"Zendesk subdomain override" env:"ZEN_SUBDOMAIN"`
	Email      string `help:"Zendesk email override" env:"ZEN_EMAIL"`
	APIToken   string `name:"api-token" help:"Zendesk API token override" env:"ZEN_API_TOKEN"`
	OAuthToken string `name:"oauth-token" help:"Zendesk OAuth token override" env:"ZEN_OAUTH_TOKEN"`
	NoInput    bool   `name:"no-input" help:"Never prompt; fail instead"`
	Verbose    bool   `help:"Enable verbose logging" short:"v"`
}

type CLI struct {
	RootFlags `embed:""`

	Version kong.VersionFlag `help:"Print version and exit"`

	Search   TicketsSearchCmd              `cmd:"" name:"search" help:"Search tickets"`
	Get      TicketsGetCmd                 `cmd:"" name:"get" help:"Get a ticket"`
	Read     TicketsContentCmd             `cmd:"" name:"read" help:"Read ticket content"`
	Download TicketsAttachmentsDownloadCmd `cmd:"" name:"download" help:"Download ticket attachments"`

	Auth       AuthCmd    `cmd:"" help:"Manage Zendesk auth profiles"`
	Tickets    TicketsCmd `cmd:"" help:"Ticket operations"`
	Groups     GroupsCmd  `cmd:"" help:"Group operations"`
	Users      UsersCmd   `cmd:"" help:"User operations"`
	VersionCmd VersionCmd `cmd:"" name:"version" help:"Print version"`
}

type AppContext struct {
	Mode   outfmt.Mode
	Stdout io.Writer
	Stderr io.Writer
}

func (a *AppContext) IsJSON() bool  { return a != nil && a.Mode == outfmt.JSON }
func (a *AppContext) IsPlain() bool { return a != nil && a.Mode == outfmt.Plain }
func (a *AppContext) IsHuman() bool { return a != nil && a.Mode == outfmt.Human }

func (a *AppContext) WriteJSON(v any) error {
	return outfmt.WriteJSON(a.Stdout, v)
}

func (a *AppContext) PrintTable(headers []string, rows [][]string) error {
	if a.IsPlain() {
		if len(headers) > 0 {
			_, _ = fmt.Fprintln(a.Stdout, strings.Join(headers, "\t"))
		}
		for _, row := range rows {
			_, _ = fmt.Fprintln(a.Stdout, strings.Join(row, "\t"))
		}
		return nil
	}
	w := tabwriter.NewWriter(a.Stdout, 0, 8, 2, ' ', 0)
	if len(headers) > 0 {
		_, _ = fmt.Fprintln(w, strings.Join(headers, "\t"))
	}
	for _, row := range rows {
		_, _ = fmt.Fprintln(w, strings.Join(row, "\t"))
	}
	return w.Flush()
}

func (a *AppContext) PrintKeyValues(rows [][2]string) error {
	if a.IsPlain() {
		for _, row := range rows {
			_, _ = fmt.Fprintf(a.Stdout, "%s\t%s\n", row[0], row[1])
		}
		return nil
	}
	w := tabwriter.NewWriter(a.Stdout, 0, 8, 2, ' ', 0)
	for _, row := range rows {
		_, _ = fmt.Fprintf(w, "%s\t%s\n", row[0], row[1])
	}
	return w.Flush()
}

func (a *AppContext) Infof(format string, args ...any) {
	_, _ = fmt.Fprintf(a.Stderr, format+"\n", args...)
}

type ExitError struct {
	Code int
	Err  error
}

func (e *ExitError) Error() string {
	if e == nil || e.Err == nil {
		return ""
	}
	return e.Err.Error()
}

func (e *ExitError) Unwrap() error { return e.Err }

type exitPanic struct{ code int }

func Execute(args []string) (err error) {
	if len(args) == 0 {
		args = []string{"--help"}
	}
	root := &CLI{}
	parser, err := kong.New(
		root,
		kong.Name("zen"),
		kong.Description("Zendesk in your terminal"),
		kong.Vars{"version": VersionString()},
		kong.Writers(os.Stdout, os.Stderr),
		kong.Exit(func(code int) { panic(exitPanic{code: code}) }),
	)
	if err != nil {
		return err
	}

	defer func() {
		if r := recover(); r != nil {
			if ep, ok := r.(exitPanic); ok {
				if ep.code == 0 {
					err = nil
					return
				}
				err = &ExitError{Code: ep.code, Err: errors.New("exited")}
				return
			}
			panic(r)
		}
	}()

	kctx, err := parser.Parse(args)
	if err != nil {
		var parseErr *kong.ParseError
		if errors.As(err, &parseErr) {
			return &ExitError{Code: 2, Err: parseErr}
		}
		return err
	}

	mode, err := outfmt.FromFlags(root.JSON, root.Plain)
	if err != nil {
		return &ExitError{Code: 2, Err: err}
	}
	app := &AppContext{Mode: mode, Stdout: os.Stdout, Stderr: os.Stderr}
	kctx.Bind(app)
	kctx.Bind(&root.RootFlags)

	if err := kctx.Run(); err != nil {
		return normalizeError(err)
	}
	return nil
}

func VersionString() string {
	v := strings.TrimSpace(version)
	if v == "" {
		v = "dev"
	}
	if c := strings.TrimSpace(commit); c != "" {
		return v + " (" + c + ")"
	}
	return v
}

func ExitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *ExitError
	if errors.As(err, &exitErr) && exitErr.Code != 0 {
		return exitErr.Code
	}
	var apiErr *zendeskapi.Error
	if errors.As(err, &apiErr) {
		switch apiErr.Status {
		case 401, 403:
			return 3
		case 404:
			return 4
		case 429:
			return 5
		default:
			return 1
		}
	}
	return 1
}

func normalizeError(err error) error {
	if err == nil {
		return nil
	}
	var exitErr *ExitError
	if errors.As(err, &exitErr) {
		return err
	}
	var apiErr *zendeskapi.Error
	if errors.As(err, &apiErr) {
		return err
	}
	return &ExitError{Code: 1, Err: err}
}

func usage(msg string) error {
	return &ExitError{Code: 2, Err: errors.New(msg)}
}

type VersionCmd struct{}

func (VersionCmd) Run(app *AppContext) error {
	_, err := fmt.Fprintln(app.Stdout, VersionString())
	return err
}
