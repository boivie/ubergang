// Package cli is the ubergang command line: the commands that run the server,
// which package main adds, and the client of the public API.
package cli

import (
	"boivie/ubergang/internal/version"
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/spf13/cobra"
)

// Exit codes. They are part of the CLI's interface, documented in
// docs/cli.md.
const (
	exitOK           = 0
	exitError        = 1
	exitUsage        = 2
	exitNotFound     = 3
	exitConflict     = 4
	exitUnauthorized = 5
)

type app struct {
	stdin  io.Reader
	stdout io.Writer
	stderr io.Writer

	// The client commands' flags.
	url        string
	configPath string
	output     string
}

// Command groups, in the root command's help.
const (
	groupServer = "server"
	groupClient = "client"
)

// Run runs the command line with `args` and returns the exit code. `server`
// are the commands that run the server and work on its database.
func Run(ctx context.Context, args []string, stdin io.Reader, stdout, stderr io.Writer, server ...*cobra.Command) int {
	a := &app{stdin: stdin, stdout: stdout, stderr: stderr, output: outputText}
	root := newRootCmd(a, server...)
	root.SetArgs(args)
	err := root.ExecuteContext(ctx)
	if err == nil {
		return exitOK
	}
	a.printError(err)
	return exitCode(err)
}

func newRootCmd(a *app, server ...*cobra.Command) *cobra.Command {
	client := []*cobra.Command{
		a.clientCmd(newBackupCmd(a)),
		a.clientCmd(newLoginCmd(a)),
		a.clientCmd(newLogoutCmd(a)),
		a.clientCmd(newMqttCmd(a)),
	}
	root := GroupCmd(&cobra.Command{
		Use:   "ubergang",
		Short: "Ubergang, an identity-aware proxy, and its command-line client",
		Long: `Ubergang is an identity-aware proxy. "ubergang serve" runs the server.

The client commands control a server through its public API. Authenticate
with an API key, created under Users → API keys in the web UI, either with
"ubergang login" or with the UBERGANG_URL and UBERGANG_API_KEY environment
variables.`,
		Version: version.String(),
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if a.output != outputText && a.output != outputJSON {
				return usageErrorf("invalid --output %q: must be %q or %q", a.output, outputText, outputJSON)
			}
			return nil
		},
		SilenceUsage:  true,
		SilenceErrors: true,
	}, append(append(server, client...), newVersionCmd(a))...)
	root.AddGroup(
		&cobra.Group{ID: groupServer, Title: "Server commands:"},
		&cobra.Group{ID: groupClient, Title: "Client commands, using a server's public API:"},
	)
	for _, cmd := range server {
		cmd.GroupID = groupServer
	}
	for _, cmd := range client {
		cmd.GroupID = groupClient
	}
	root.SetIn(a.stdin)
	root.SetOut(a.stdout)
	root.SetErr(a.stderr)
	root.SetFlagErrorFunc(func(cmd *cobra.Command, err error) error {
		return &usageError{err}
	})
	root.CompletionOptions.HiddenDefaultCmd = true
	return root
}

// clientCmd adds the flags that the client commands share to `cmd` and its
// subcommands. They aren't on the root command, as the server commands don't
// use them.
func (a *app) clientCmd(cmd *cobra.Command) *cobra.Command {
	flags := cmd.PersistentFlags()
	flags.StringVar(&a.url, "url", "",
		"URL of the server's admin host, such as https://admin.example.com (env UBERGANG_URL)")
	flags.StringVar(&a.configPath, "config", "",
		"config file (env UBERGANG_CONFIG, default ~/.config/ubergang/config.yaml)")
	a.outputFlag(cmd)
	return cmd
}

func (a *app) outputFlag(cmd *cobra.Command) {
	cmd.PersistentFlags().StringVarP(&a.output, "output", "o", outputText, "output format: text or json")
}

// GroupCmd sets up a command that only has subcommands. Unlike cobra's
// default, an unknown subcommand is an error rather than showing the help.
func GroupCmd(cmd *cobra.Command, children ...*cobra.Command) *cobra.Command {
	cmd.Args = cobra.ArbitraryArgs
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		if len(args) > 0 {
			return usageErrorf("unknown command %q for %q", args[0], cmd.CommandPath())
		}
		return cmd.Help()
	}
	cmd.AddCommand(children...)
	return cmd
}

// ExactArgs is cobra.ExactArgs, but returns a usage error.
func ExactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(n)(cmd, args); err != nil {
			return &usageError{err}
		}
		return nil
	}
}

type usageError struct{ err error }

func (e *usageError) Error() string { return e.err.Error() }
func (e *usageError) Unwrap() error { return e.err }

func usageErrorf(format string, args ...any) error {
	return &usageError{fmt.Errorf(format, args...)}
}

func exitCode(err error) int {
	var usageErr *usageError
	if errors.As(err, &usageErr) {
		return exitUsage
	}
	var apiErr *apiError
	if errors.As(err, &apiErr) {
		switch apiErr.code {
		case "not_found":
			return exitNotFound
		case "conflict":
			return exitConflict
		case "unauthorized", "insufficient_scope":
			return exitUnauthorized
		}
	}
	return exitError
}

func newVersionCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "version",
		Short: "Print the version",
		Args:  ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			c, d := version.BuildInfo()
			if a.output == outputJSON {
				return a.printJSON(map[string]string{"version": version.Version, "commit": c, "date": d})
			}
			_, err := fmt.Fprintln(a.stdout, "ubergang "+version.String())
			return err
		},
	}
	a.outputFlag(cmd)
	return cmd
}
