package commands

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"modernc.org/sqlite"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

// IsDemoEnabled reports whether public demo mode (DEMO_RESET=true) is active.
func IsDemoEnabled() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("DEMO_RESET")), "true")
}

// DemoEnabled is a schedule predicate checking whether demo auto-reset is enabled.
func DemoEnabled(context.Context) (bool, error) {
	return IsDemoEnabled(), nil
}

// DemoReset puts the seeded data back and removes uploaded files.
// Refuses to run unless DEMO_RESET=true so real deployments cannot lose data.
type DemoReset struct{}

func (*DemoReset) Name() string        { return "demo:reset" }
func (*DemoReset) Description() string { return "Restore the public demo to its seeded state" }

func (*DemoReset) Run(ctx context.Context, c *console.Console) error {
	if !IsDemoEnabled() {
		return errors.New("demo:reset refuses to run unless DEMO_RESET=true")
	}
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if err := RestoreDemo(ctx, func(url string) error {
		seed := exec.CommandContext(ctx, self, "migrate:fresh", "--seed", "--force")
		seed.Env = append(os.Environ(), "DATABASE_URL="+url)
		if out, err := seed.CombinedOutput(); err != nil {
			return fmt.Errorf("%w\n%s", err, out)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := os.RemoveAll(filepath.Join("storage", "uploads")); err != nil {
		return err
	}
	c.Linef("%s Demo restored.", time.Now().Format(time.RFC3339))
	return nil
}

// RestoreDemo lets seed fill a new database, then copies it over the live one.
// When seed fails, the live database stays as it was.
func RestoreDemo(ctx context.Context, seed func(url string) error) error {
	type row struct {
		File string `db:"file"`
	}
	live, err := db.SelectOne[row](ctx, "SELECT file FROM pragma_database_list WHERE name = 'main'")
	if err != nil {
		return err
	}
	if live.File == "" {
		return errors.New("demo:reset needs a SQLite database file")
	}

	fresh := live.File + ".fresh"
	discard := func() {
		for _, suffix := range []string{"", "-wal", "-shm"} {
			_ = os.Remove(fresh + suffix)
		}
	}
	discard()
	defer discard()

	if err := seed("sqlite://" + fresh); err != nil {
		return fmt.Errorf("seeding failed, the current demo was kept: %w", err)
	}
	if err := copyDatabase(ctx, fresh, live.File); err != nil {
		return fmt.Errorf("replacing the demo failed, the current demo was kept: %w", err)
	}
	return nil
}

// copyDatabase must not rename files: the web server keeps the live one open and would go on using the old data.
func copyDatabase(ctx context.Context, from, to string) error {
	pool, err := sql.Open("sqlite", to+"?_pragma=busy_timeout(15000)")
	if err != nil {
		return err
	}
	defer pool.Close()
	conn, err := pool.Conn(ctx)
	if err != nil {
		return err
	}
	defer conn.Close()

	return conn.Raw(func(raw any) error {
		target, ok := raw.(interface {
			NewRestore(string) (*sqlite.Backup, error)
		})
		if !ok {
			return errors.New("the SQLite driver cannot restore a database")
		}
		restore, err := target.NewRestore(from)
		if err != nil {
			return err
		}
		// All pages in one step is one transaction, so visitors see the old demo or the new one, never half of it.
		_, err = restore.Step(-1)
		return errors.Join(err, restore.Finish())
	})
}
