package tenancy

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"

	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
)

// Driver is Laravel's PostgreSQL driver whose connections act for the box of each statement's
// context: before a statement whose box differs from the connection's, it sets app.box_id, which
// the row level security policies of the box tables read (an empty value shows no box at all).
var Driver db.Driver = pgDriver{}

type pgDriver struct{}

func (pgDriver) Schemes() []string            { return postgres.Driver.Schemes() }
func (pgDriver) Failure(err error) db.Failure { return postgres.Driver.Failure(err) }
func (pgDriver) Code(err error) string        { return postgres.Driver.Code(err) }

// Open opens the pool as postgres.Driver does (go.laravel.com v0.3.0), with connections that
// follow the box. Compare with that driver when upgrading the framework.
func (pgDriver) Open(cfg db.Config) (*sql.DB, db.Dialect, error) {
	config, err := pgx.ParseConfig(cfg.URL)
	if err != nil {
		return nil, 0, err
	}
	if _, set := config.RuntimeParams["timezone"]; !set {
		config.RuntimeParams["timezone"] = "UTC"
	}
	base := stdlib.GetConnector(*config, stdlib.OptionAfterConnect(encodeExactly))
	pool := sql.OpenDB(connector{cfg.WrapConnector(base)})
	cfg.Apply(pool)

	return pool, db.Postgres, nil
}

type connector struct{ driver.Connector }

func (c connector) Connect(ctx context.Context) (driver.Conn, error) {
	inner, err := c.Connector.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &conn{Conn: inner}, nil
}

// conn remembers which box its session acts for, so it only sets app.box_id when the box changes.
// database/sql never uses a connection from two goroutines at once.
type conn struct {
	driver.Conn
	box   string
	known bool
}

func (c *conn) follow(ctx context.Context) error {
	want := ""
	if id, ok := ID(ctx); ok {
		want = strconv.FormatInt(id, 10)
	}
	if c.known && c.box == want {
		return nil
	}
	execer, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return fmt.Errorf("tenancy: the connection cannot set the box")
	}
	c.known = false
	if _, err := execer.ExecContext(ctx, "select set_config('app.box_id', $1, false)", []driver.NamedValue{{Ordinal: 1, Value: want}}); err != nil {
		return err
	}
	c.box, c.known = want, true
	return nil
}

// forget is for a rollback, which takes back a set_config run in the transaction.
func (c *conn) forget() { c.known = false }

func (c *conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	execer, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	if err := c.follow(ctx); err != nil {
		return nil, err
	}
	if rollsBack(query) {
		defer c.forget()
	}
	result, err := execer.ExecContext(ctx, query, args)
	if c.replan(err) {
		return execer.ExecContext(ctx, query, args)
	}
	return result, err
}

func (c *conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	queryer, ok := c.Conn.(driver.QueryerContext)
	if !ok {
		return nil, driver.ErrSkip
	}
	if err := c.follow(ctx); err != nil {
		return nil, err
	}
	if rollsBack(query) {
		defer c.forget()
	}
	rows, err := queryer.QueryContext(ctx, query, args)
	if c.replan(err) {
		return queryer.QueryContext(ctx, query, args)
	}
	return rows, err
}

// replan is postgres.Driver's: a statement whose cached plan PostgreSQL refuses, because a
// migration changed its columns (select * once a column is added), runs once more, outside a
// transaction, since the first run did nothing.
func (c *conn) replan(err error) bool {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok || pgErr.Code != "0A000" || pgErr.Routine != "RevalidateCachedQuery" {
		return false
	}
	inner, ok := c.Conn.(*stdlib.Conn)
	return ok && inner.Conn().PgConn().TxStatus() == 'I'
}

func (c *conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	var (
		inner driver.Stmt
		err   error
	)
	if preparer, ok := c.Conn.(driver.ConnPrepareContext); ok {
		inner, err = preparer.PrepareContext(ctx, query)
	} else {
		inner, err = c.Conn.Prepare(query)
	}
	if err != nil {
		return nil, err
	}
	return &stmt{Stmt: inner, conn: c}, nil
}

func (c *conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	if err := c.follow(ctx); err != nil {
		return nil, err
	}
	var (
		inner driver.Tx
		err   error
	)
	if beginner, ok := c.Conn.(driver.ConnBeginTx); ok {
		inner, err = beginner.BeginTx(ctx, opts)
	} else {
		inner, err = c.Conn.Begin() //nolint:staticcheck // drivers without BeginTx
	}
	if err != nil {
		return nil, err
	}
	return &tx{Tx: inner, conn: c}, nil
}

func (c *conn) Ping(ctx context.Context) error {
	if pinger, ok := c.Conn.(driver.Pinger); ok {
		return pinger.Ping(ctx)
	}
	return nil
}

func (c *conn) ResetSession(ctx context.Context) error {
	if resetter, ok := c.Conn.(driver.SessionResetter); ok {
		return resetter.ResetSession(ctx)
	}
	return nil
}

func (c *conn) IsValid() bool {
	if validator, ok := c.Conn.(driver.Validator); ok {
		return validator.IsValid()
	}
	return true
}

func (c *conn) CheckNamedValue(value *driver.NamedValue) error {
	if checker, ok := c.Conn.(driver.NamedValueChecker); ok {
		return checker.CheckNamedValue(value)
	}
	return driver.ErrSkip
}

type tx struct {
	driver.Tx
	conn *conn
}

func (t *tx) Rollback() error {
	defer t.conn.forget()
	return t.Tx.Rollback()
}

type stmt struct {
	driver.Stmt
	conn *conn
}

func (s *stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	if err := s.conn.follow(ctx); err != nil {
		return nil, err
	}
	if execer, ok := s.Stmt.(driver.StmtExecContext); ok {
		return execer.ExecContext(ctx, args)
	}
	return nil, fmt.Errorf("tenancy: the statement cannot run with a context")
}

func (s *stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	if err := s.conn.follow(ctx); err != nil {
		return nil, err
	}
	if queryer, ok := s.Stmt.(driver.StmtQueryContext); ok {
		return queryer.QueryContext(ctx, args)
	}
	return nil, fmt.Errorf("tenancy: the statement cannot run with a context")
}

// CheckNamedValue converts arguments as the statement would, or else as its connection would,
// which is what database/sql does without the wrapper.
func (s *stmt) CheckNamedValue(value *driver.NamedValue) error {
	if checker, ok := s.Stmt.(driver.NamedValueChecker); ok {
		return checker.CheckNamedValue(value)
	}
	return s.conn.CheckNamedValue(value)
}

func rollsBack(query string) bool {
	query = strings.TrimSpace(query)
	return len(query) >= 8 && strings.EqualFold(query[:8], "rollback")
}

// encodeExactly is postgres.Driver's: pgx would write a time to a timestamp as its wall clock in
// its own location, and truncate a float bound to an integer. Here the time is written in UTC,
// and the float is an error unless it's whole.
func encodeExactly(_ context.Context, conn *pgx.Conn) error {
	types := conn.TypeMap()
	for _, oid := range []uint32{pgtype.TimestampOID, pgtype.Int2OID, pgtype.Int4OID, pgtype.Int8OID} {
		t, _ := types.TypeForOID(oid)
		types.RegisterType(&pgtype.Type{Name: t.Name, OID: t.OID, Codec: exact{t.Codec}})
	}
	return nil
}

type exact struct{ pgtype.Codec }

func (c exact) PlanEncode(m *pgtype.Map, oid uint32, format int16, value any) pgtype.EncodePlan {
	plan := c.Codec.PlanEncode(m, oid, format, value)
	if plan == nil {
		return nil
	}
	switch value.(type) {
	case pgtype.TimestampValuer:
		return encodePlan(func(value any, buf []byte) ([]byte, error) {
			ts, err := value.(pgtype.TimestampValuer).TimestampValue()
			if err != nil {
				return nil, err
			}
			ts.Time = ts.Time.UTC()
			return plan.Encode(ts, buf)
		})
	case pgtype.Float64Valuer:
		return encodePlan(func(value any, buf []byte) ([]byte, error) {
			f, err := value.(pgtype.Float64Valuer).Float64Value()
			if err != nil {
				return nil, err
			}
			if f.Valid && f.Float64 != math.Trunc(f.Float64) {
				return nil, fmt.Errorf("db: PostgreSQL takes an integer here, but %v has a fraction", f.Float64)
			}
			return plan.Encode(value, buf)
		})
	}
	return plan
}

type encodePlan func(value any, buf []byte) ([]byte, error)

func (p encodePlan) Encode(value any, buf []byte) ([]byte, error) { return p(value, buf) }
