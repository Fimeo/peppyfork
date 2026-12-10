// Package readiness tells a load balancer whether this server can take traffic: /up only says the
// process started, this also reaches the database and Redis, which every page needs.
package readiness

import (
	"log/slog"
	"net/http"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response {
	checks := map[string]string{"database": "ok", "cache": "ok"}
	status := http.StatusOK
	if _, err := db.SelectOne[int](r, "select 1"); err != nil {
		slog.ErrorContext(r, "Readiness: database unreachable.", "error", err)
		checks["database"], status = "down", http.StatusServiceUnavailable
	}
	if err := cache.Put(r, "ready", time.Now().Unix(), time.Minute); err != nil {
		slog.ErrorContext(r, "Readiness: cache unreachable.", "error", err)
		checks["cache"], status = "down", http.StatusServiceUnavailable
	}
	return web.JSON(checks).WithStatus(status).WithHeader("Cache-Control", "no-store")
}
