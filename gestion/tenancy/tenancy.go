// Package tenancy keeps each box's data to itself. Every box shares one database: the tables of a
// box's data carry a box_id, and PostgreSQL row level security shows and accepts only the rows of
// the box set on the connection (app.box_id). Driver sets it before every statement from the box
// the statement's context carries, so no query can forget the filter.
//
// A request learns its box from Identify (the subdomain, or the X-Box header of an API call); a
// queued job inherits it from the context that dispatched it; a scheduled task runs once per box
// with Each.
package tenancy

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/log"
)

const key = "box"

// With returns ctx acting for the box. Its log lines name the box, and the jobs it dispatches run
// for the same box.
func With(ctx context.Context, boxID int64) context.Context {
	return log.With(ctx, key, boxID)
}

// ID is the box ctx acts for.
func ID(ctx context.Context) (int64, bool) {
	v, ok := log.Value(ctx, key)
	if !ok {
		return 0, false
	}
	// A queued job reads its values back from JSON.
	switch v.Kind() {
	case slog.KindInt64:
		return v.Int64(), v.Int64() > 0
	case slog.KindUint64:
		return int64(v.Uint64()), v.Uint64() > 0
	case slog.KindFloat64:
		return int64(v.Float64()), v.Float64() > 0
	case slog.KindString:
		id, err := strconv.ParseInt(v.String(), 10, 64)
		return id, err == nil && id > 0
	}
	return 0, false
}

// Key prefixes a cache or rate limit key with the box, so two boxes never share a counter.
func Key(ctx context.Context, name string) string {
	id, _ := ID(ctx)
	return "box:" + strconv.FormatInt(id, 10) + ":" + name
}

// Each runs fn once per box, acting for it, one after the other even when one fails: a scheduled
// task does every box's work. A context that already acts for a box runs fn for that box only.
func Each(ctx context.Context, fn func(ctx context.Context) error) error {
	if _, ok := ID(ctx); ok {
		return fn(ctx)
	}
	ids, err := db.Select[int64](ctx, "select id from box_settings order by id")
	if err != nil {
		return err
	}
	var errs []error
	for _, id := range ids {
		if err := fn(With(ctx, id)); err != nil {
			errs = append(errs, fmt.Errorf("box %d: %w", id, err))
		}
	}
	return errors.Join(errs...)
}

// Named returns ctx acting for the box of a slug, for a console command or a seeder; an empty slug
// is the context's own box, or else the first box.
func Named(ctx context.Context, slug string) (context.Context, error) {
	if slug == "" {
		if _, ok := ID(ctx); ok {
			return ctx, nil
		}
	}
	id, err := find(ctx, slug, true)
	if err != nil {
		return ctx, err
	}
	if id == 0 {
		if slug == "" {
			return ctx, errors.New("aucune box n'existe encore")
		}
		return ctx, fmt.Errorf("aucune box ne s'appelle %q", slug)
	}
	return With(ctx, id), nil
}

// Without returns ctx acting for no box, to look across boxes: the list of boxes, the box of a
// payment account.
func Without(ctx context.Context) context.Context {
	return log.Without(ctx, key)
}
