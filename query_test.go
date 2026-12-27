package query

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
)

func TestMatchesContextErrors(t *testing.T) {
	var flags QueryFlags
	if err := flags.Set("name=campus"); err != nil {
		t.Fatal(err)
	}
	qs := &QuerySet{Mode: QUERYSET_MODE_ANY, Queries: flags}
	body := []byte(`{"name":"campus"}`)

	canceled, cancel := context.WithCancel(context.Background())
	cancel()
	expired, stop := context.WithDeadline(context.Background(), time.Unix(0, 0))
	defer stop()

	for _, ctx := range []context.Context{canceled, expired} {
		matched, err := Matches(ctx, qs, body)
		if matched || !errors.Is(err, ctx.Err()) {
			t.Errorf("Matches = (%v, %v), want (false, %v)", matched, err, ctx.Err())
		}
	}

	matched, err := Matches(context.Background(), qs, []byte("{}"))
	if matched || err != nil {
		t.Errorf("missing path: Matches = (%v, %v), want (false, nil)", matched, err)
	}
}

func TestMatches(t *testing.T) {

	ctx := context.Background()

	slog.SetLogLoggerLevel(LevelTrace)

	doc := []byte(`{"properties": { "wof:placetype": "campus" }`)

	flags := []string{
		"properties.wof:placetype=campus",
		"properties.wof:placetype=locality",
	}

	qf := new(QueryFlags)

	for _, fl := range flags {

		err := qf.Set(fl)

		if err != nil {
			t.Fatalf("Failed to set flag '%s', %v", fl, err)
		}
	}

	qs := &QuerySet{
		Queries: *qf,
		Mode:    "ANY",
	}

	matches, err := Matches(ctx, qs, doc)

	if err != nil {
		t.Fatalf("Failed to match, %v", err)
	}

	if !matches {
		t.Fatalf("Invalid match in ANY mode")
	}

	qs2 := &QuerySet{
		Queries: *qf,
		Mode:    "ALL",
	}

	matches2, err := Matches(ctx, qs2, doc)

	if err != nil {
		t.Fatalf("Failed to match, %v", err)
	}

	if matches2 {
		t.Fatalf("Invalid match in ALL mode")
	}

}
