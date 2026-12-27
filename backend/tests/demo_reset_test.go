package tests

import (
	"context"
	"errors"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"

	"jahitin/commands"
)

func TestDemoResetKeepsTheDemoUntilANewOneIsReady(t *testing.T) {
	client := fileClient(t)
	ctx := client.Context()
	if _, err := db.Exec(ctx, "CREATE TABLE marks (name TEXT)"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(ctx, "INSERT INTO marks VALUES ('old')"); err != nil {
		t.Fatal(err)
	}
	mark := func() string {
		type row struct {
			Name string `db:"name"`
		}
		got, err := db.SelectOne[row](ctx, "SELECT name FROM marks")
		if err != nil {
			t.Fatal(err)
		}
		return got.Name
	}
	seed := func(url string) error {
		conn, err := db.Open(db.Config{URL: url}, sqlite.Driver)
		if err != nil {
			return err
		}
		defer conn.Close()
		if _, err := conn.Exec(context.Background(), "CREATE TABLE marks (name TEXT)"); err != nil {
			return err
		}
		_, err = conn.Exec(context.Background(), "INSERT INTO marks VALUES ('new')")
		return err
	}

	broken := errors.New("seeder broke")
	if err := commands.RestoreDemo(ctx, func(url string) error { return errors.Join(seed(url), broken) }); !errors.Is(err, broken) {
		t.Fatalf("err = %v, want the seeder's error", err)
	}
	if got := mark(); got != "old" {
		t.Fatalf("after a failed reset the demo holds %q, want it untouched", got)
	}

	if err := commands.RestoreDemo(ctx, seed); err != nil {
		t.Fatal(err)
	}
	if got := mark(); got != "new" {
		t.Fatalf("after a reset the open connection reads %q, want the new demo", got)
	}
}
