// Command homelibrary runs the Home Library server and its maintenance commands.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"homelibrary/internal/api"
	"homelibrary/internal/auth"
	"homelibrary/internal/backup"
	"homelibrary/internal/catalog"
	"homelibrary/internal/config"
	"homelibrary/internal/db"
	"homelibrary/internal/extract"
	"homelibrary/internal/server"
	"homelibrary/internal/version"
)

const usage = `usage: homelibrary <command>

  serve                     run the server (default)
  read-text                 run the text service: read one document's words for the server
  migrate                   apply pending migrations and print the schema version
  backup                    snapshot the database, covers, and documents; prune old snapshots
  setup-code [name]         print a one-time code that adds a passkey on a device
  import <file> [not-owned] import an export from Bookshelf, Goodreads, LibraryThing, or
                            EndNote (XML); books not marked owned: leave, library, or wishlist
  openapi                   print the OpenAPI document
  dev-session               print a signed-in session cookie (development only)
  version                   print the build information`

func main() {
	cmd := "serve"
	if len(os.Args) > 1 {
		cmd = os.Args[1]
	}
	var err error
	switch cmd {
	case "serve":
		err = serve()
	case "read-text":
		err = readText()
	case "migrate":
		err = migrate()
	case "backup":
		err = runBackup()
	case "setup-code":
		err = setupCode(os.Args[2:])
	case "import":
		err = importFile(os.Args[2:])
	case "openapi":
		err = openapi()
	case "dev-session":
		err = devSession()
	case "version":
		fmt.Println(version.String())
	default:
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "homelibrary:", err)
		os.Exit(1)
	}
}

func serve() (err error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	level := new(slog.LevelVar)
	level.Set(cfg.LogLevel)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	app, err := server.New(ctx, cfg, logger, level)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, app.Close()) }()
	if err := app.Listen(ctx); err != nil {
		return err
	}
	logger.Info("stopped")
	return nil
}

// newLogger is the one shape of log line: JSON on stdout, which journald captures. The
// server's own logger has the same shape over a level the owner may change (serve).
func newLogger(cfg config.Config) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel}))
}

func migrate() (err error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	v, err := db.Migrate(context.Background(), database.Write)
	if err != nil {
		return err
	}
	fmt.Println("schema version", v)
	return nil
}

// runBackup is the nightly timer's job. It never migrates: the live service owns the schema.
func runBackup() (err error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	path, err := backup.Run(context.Background(), database.Write, backup.Options{
		Dir: cfg.Backup.Dir, Keep: cfg.Backup.Keep, Logger: newLogger(cfg),
		Files: map[string]string{"media": cfg.MediaDir, "documents": cfg.DocsDir},
	})
	if err != nil {
		return err
	}
	fmt.Println(path)
	return nil
}

func setupCode(args []string) (err error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	if _, err := db.Migrate(ctx, database.Write); err != nil {
		return err
	}
	name := strings.TrimSpace(strings.Join(args, " "))
	if name == "" {
		name = "Owner"
	}
	q := db.New(database.Write)
	owner, err := auth.EnsureOwner(ctx, q, name)
	if err != nil {
		return err
	}
	code, expires, err := auth.NewSetupCode(ctx, q, owner.ID, 30*time.Minute)
	if err != nil {
		return err
	}
	fmt.Printf("Setup code for %s: %s (until %s)\n", owner.Name, code, expires.Local().Format("15:04"))
	for _, o := range cfg.Origins {
		fmt.Printf("  %s/setup\n", o)
	}
	return nil
}

func importFile(args []string) (err error) {
	if len(args) < 1 || len(args) > 2 {
		return errors.New("import needs the path of the export file, and may say where books not marked owned go")
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	f, err := os.Open(args[0]) //nolint:gosec // the path the owner typed on the command line, to read
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }() // opened to read
	ctx := context.Background()
	database, _, svc, err := server.Services(ctx, cfg, newLogger(cfg))
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	o := catalog.ImportOptions{NotOwned: "leave"}
	if len(args) > 1 {
		o.NotOwned = args[1]
	}
	if o.NotOwned != "leave" && o.NotOwned != "library" && o.NotOwned != "wishlist" {
		return fmt.Errorf("books not marked owned go to leave, library, or wishlist, not %q", o.NotOwned)
	}
	rep, err := svc.ImportFile(ctx, f, o)
	if err != nil {
		return err
	}
	fmt.Printf("%s, %d rows: %d books added, %d documents added, %d matched, %d imported before, %d wanted, %d not owned, %d without an ISBN; %d queued for lookup\n",
		rep.Source, rep.Rows, rep.Added, rep.Documents, rep.Matched, rep.Already, rep.Wanted, rep.NotOwned, rep.NoISBN, rep.Queued)
	for _, p := range rep.Problems {
		fmt.Println("  ", p)
	}
	return nil
}

func openapi() error {
	spec, err := api.Spec()
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(append(spec, '\n'))
	return err
}

// devSession signs the owner in for a browser that cannot make a passkey, such as an
// automated one. It refuses unless every origin is this machine.
func devSession() (err error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if !cfg.Local() {
		return errors.New("dev-session runs only when every HL_ORIGINS entry is localhost")
	}
	ctx := context.Background()
	database, err := db.Open(cfg.DBPath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	if _, err := db.Migrate(ctx, database.Write); err != nil {
		return err
	}
	owner, err := auth.EnsureOwner(ctx, db.New(database.Write), "Owner")
	if err != nil {
		return err
	}
	token, err := auth.NewSessionToken(ctx, auth.NewSessionManager(database.Write, database.Read, false), owner.ID)
	if err != nil {
		return err
	}
	fmt.Println("hl_session=" + token)
	return nil
}

// readText is the text service: it reads one document's file for the web server, sent over a
// unix socket, then ends, and its unit starts it again for the next. It runs under an account
// of its own that reaches neither the library nor its settings, since a file can be made to
// take over the tools that open it.
func readText() (err error) {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.TextSocket == "" {
		return errors.New("HL_TEXT_SOCKET names no socket to listen on")
	}
	logger := newLogger(cfg).With("service", "text")
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// The last run's socket stays when it was killed.
	if err := os.Remove(cfg.TextSocket); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	ln, err := new(net.ListenConfig).Listen(ctx, "unix", cfg.TextSocket)
	if err != nil {
		return err
	}
	// The web server's account is in this service's group, and asks through it.
	if err := os.Chmod(cfg.TextSocket, 0o660); err != nil { //nolint:gosec // the group is the web server's way in
		return errors.Join(err, ln.Close())
	}
	return extract.Tools{}.ServeOne(ctx, ln, catalog.FileLimit, logger)
}
