package tenancy

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

// Config says how a request names its box.
type Config struct {
	// Domain is the domain whose subdomains are the boxes: with peppy.fr, a request to
	// lyon.peppy.fr acts for the box whose slug is lyon. Empty, hosts name no box.
	Domain string
	// Default is the slug of the box a request acts for when it names none, as on localhost
	// while developing. Empty, such a request acts for no box, unless Fallback is on.
	Default string
	// Fallback lets a request that names no box act for the first box (development and tests,
	// with a single box).
	Fallback bool
}

// Header names the box of an API call (its slug), for an app that talks to several boxes from the
// same host.
const Header = "X-Box"

// Identify finds the box a request acts for: the X-Box header of an API call, then the subdomain,
// then the box the context already acts for (tests), then the default box. It never refuses a
// request (the health checks need no box); Require does.
type Identify struct {
	Config func(ctx context.Context) Config
}

func (m Identify) Handle(r *web.Request, next web.Next) *web.Response {
	cfg := m.Config(r)
	slug := ""
	if strings.HasPrefix(r.URL.Path, "/api/") {
		slug = strings.ToLower(strings.TrimSpace(r.Header.Get(Header)))
	}
	if slug == "" {
		slug = subdomain(r.Host, cfg.Domain)
	}
	if slug == "" {
		if _, ok := ID(r); ok {
			return next(r)
		}
		slug = cfg.Default
	}
	id, err := find(r, slug, cfg.Fallback)
	if err != nil {
		return web.Fail(err)
	}
	if id == 0 {
		return next(r)
	}
	return next(r.WithContext(With(r, id)))
}

// Require refuses a request that acts for no box, as for a box that does not exist: 404.
type Require struct{}

func (Require) Handle(r *web.Request, next web.Next) *web.Response {
	if _, ok := ID(r); !ok {
		return web.Abort(http.StatusNotFound)
	}
	return next(r)
}

func subdomain(host, domain string) string {
	if domain == "" {
		return ""
	}
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	host = strings.ToLower(host)
	label, found := strings.CutSuffix(host, "."+strings.ToLower(domain))
	if !found || label == "" || strings.Contains(label, ".") || label == "www" {
		return ""
	}
	return label
}

// find reads the box of a slug, or the first box with fallback; 0 when there is none. A slug
// that names no box is not cached, so a box opens as soon as it is created.
func find(ctx context.Context, slug string, fallback bool) (int64, error) {
	if slug == "" && !fallback {
		return 0, nil
	}
	id, err := cache.Remember(ctx, "tenancy:box:"+slug, 10*time.Minute, func(ctx context.Context) (int64, error) {
		var (
			ids []int64
			err error
		)
		if slug == "" {
			ids, err = db.Select[int64](ctx, "select id from box_settings order by id limit 1")
		} else {
			ids, err = db.Select[int64](ctx, "select id from box_settings where slug = ?", slug)
		}
		if err == nil && len(ids) == 0 {
			err = errNoBox
		}
		if err != nil {
			return 0, err
		}
		return ids[0], nil
	})
	if errors.Is(err, errNoBox) {
		return 0, nil
	}
	return id, err
}

var errNoBox = errors.New("tenancy: no such box")

// Forget drops the cached box of a slug, once the box is renamed or deleted.
func Forget(ctx context.Context, slug string) error {
	return cache.Forget(ctx, "tenancy:box:"+slug)
}
