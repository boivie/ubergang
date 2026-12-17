// ubergang is the server and its command-line client, in one binary. The
// server commands are here, where the web app is embedded; the rest are in
// internal/cli.
package main

import (
	"boivie/ubergang/internal/cli"
	"boivie/ubergang/internal/version"
	"boivie/ubergang/server"
	"boivie/ubergang/server/db"
	"boivie/ubergang/server/models"
	"context"
	"embed"
	"fmt"
	"os"
	"os/signal"

	uglog "boivie/ubergang/server/log"

	"github.com/spf13/cobra"
)

var (
	//go:embed web/dist
	assets embed.FS
)

const ADMIN_HOST = "localhost:10443"

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	code := cli.Run(ctx, os.Args[1:], os.Stdin, os.Stdout, os.Stderr,
		newServeCmd(), newConfigureCmd(), newAccountCmd())
	stop()
	os.Exit(code)
}

func dbFlag(cmd *cobra.Command, path *string) {
	cmd.Flags().StringVar(path, "db", "ubergang.db", "Database file")
}

func openDB(path string) (*db.DB, *uglog.Log, error) {
	log := uglog.NewLogger(uglog.Fields{})
	log.Infof("Using database at %s", path)
	d, err := db.New(log, path)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to load database: %w", err)
	}
	return d, log, nil
}

func newServeCmd() *cobra.Command {
	var dbPath string
	var testMode bool
	var opts server.Options
	cmd := &cobra.Command{
		Use:   "serve",
		Short: "Run the server",
		Args:  cli.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Printf("Starting Ubergang %s, args: %v, test_mode=%v, db=%s\n", version.String(), os.Args, testMode, dbPath)
			db, log, err := openDB(dbPath)
			if err != nil {
				return err
			}
			if testMode {
				if err := enterTestMode(db); err != nil {
					return err
				}
			}

			s := server.NewServer(db, &assets, opts)
			log.Info("Server is starting...")
			done := make(chan error, 1)
			go func() { done <- s.Serve() }()
			select {
			case err := <-done:
				return err
			case <-cmd.Context().Done():
				// Interrupted: exit, as the server did before it had a context.
				return nil
			}
		},
	}
	dbFlag(cmd, &dbPath)
	cmd.Flags().BoolVar(&testMode, "test-mode", false, "Test Mode (Only used in integration tests)")
	_ = cmd.Flags().MarkHidden("test-mode")
	opts.AddFlags(cmd.Flags())
	return cmd
}

// enterTestMode configures the server for the integration tests, unless the
// database is already configured for something else.
func enterTestMode(db *db.DB) error {
	return db.UpdateConfiguration(func(old *models.Configuration) (*models.Configuration, error) {
		if old != nil && old.AdminFqdn != ADMIN_HOST {
			return nil, fmt.Errorf("test mode is restricted to integration tests")
		}
		return &models.Configuration{
			Email:        "hello@example.com",
			SiteFqdn:     "example.com",
			AdminFqdn:    ADMIN_HOST,
			IsInTestMode: true,
		}, nil
	})
}

func newConfigureCmd() *cobra.Command {
	var dbPath string
	cmd := &cobra.Command{
		Use:   "configure",
		Short: "Configure the server's email address and host names",
		Long: `Configure the server's email address, for Let's Encrypt, and its site and
admin host names, in its database. Stop the server first.`,
		Args: cli.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, _, err := openDB(dbPath)
			if err != nil {
				return err
			}
			server.Configure(db)
			return nil
		},
	}
	dbFlag(cmd, &dbPath)
	return cmd
}

func newAccountCmd() *cobra.Command {
	var dbPath string
	create := &cobra.Command{
		Use:   "create",
		Short: "Create a user account",
		Long:  `Create a user account in the server's database. Stop the server first.`,
		Args:  cli.ExactArgs(0),
		RunE: func(cmd *cobra.Command, args []string) error {
			db, _, err := openDB(dbPath)
			if err != nil {
				return err
			}
			server.CreateAccount(db)
			return nil
		},
	}
	dbFlag(create, &dbPath)
	return cli.GroupCmd(&cobra.Command{
		Use:   "account",
		Short: "Manage user accounts in the server's database",
	}, create)
}
