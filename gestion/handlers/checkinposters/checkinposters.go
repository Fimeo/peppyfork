// Package checkinposters is the QR code the box shows at its entrance, on a tablet or a screen,
// for members to check in. It changes every few minutes, so the page reloads it on its own...
package checkinposters

import (
	"fmt"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"
	"rsc.io/qr"

	"app/actions"
	"app/models"
)

// Session is a class whose check-in is open, with how many of its members have checked in...
type Session struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	StartsAt  time.Time `json:"starts_at"`
	Booked    int       `json:"booked"`
	CheckedIn int       `json:"checked_in"`
}

func Show(r *web.Request) *web.Response {
	box, err := models.Box(r)
	if err != nil {
		return web.Fail(err)
	}
	link, expires, err := actions.CheckinQRCode(r)
	if err != nil {
		return web.Fail(err)
	}
	code, err := qr.Encode(link, qr.M)
	if err != nil {
		return web.Fail(err)
	}
	sessions, err := openSessions(r, box)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Checkin/Poster", inertia.Props{
		"enabled": box.CheckinEnabled && box.CheckinQR, "qr": svg(code), "link": link,
		"expires_at": expires, "sessions": sessions,
	})
}

func openSessions(r *web.Request, box models.BoxSettings) ([]Session, error) {
	now := date.Now(r)
	classes, err := model.Query[models.Class]().With("class_type").WhereNull("cancelled_at").
		WhereLe("starts_at", now.Add(time.Duration(box.CheckinOpensMinutes)*time.Minute)).
		WhereGe("starts_at", now.Add(-time.Duration(box.CheckinClosesMinutes)*time.Minute)).
		OrderBy("starts_at").Get(r)
	if err != nil {
		return nil, err
	}
	sessions := make([]Session, 0, len(classes))
	for _, c := range classes {
		bookings, err := model.Query[models.Booking]().WhereEq("class_id", c.ID).WhereEq("status", models.Booked).Get(r)
		if err != nil {
			return nil, err
		}
		s := Session{ID: c.ID, Name: c.Title, StartsAt: c.StartsAt, Booked: len(bookings)}
		if s.Name == "" && c.ClassType != nil {
			s.Name = c.ClassType.Name
		}
		for _, b := range bookings {
			if b.CheckedInAt != nil {
				s.CheckedIn++
			}
		}
		sessions = append(sessions, s)
	}
	return sessions, nil
}

// svg draws the code's dark modules as one path, with the quiet zone the standard asks for...
func svg(code *qr.Code) string {
	const quiet = 4
	var path strings.Builder
	for y := range code.Size {
		for x := range code.Size {
			if code.Black(x, y) {
				fmt.Fprintf(&path, "M%d %dh1v1h-1z", x+quiet, y+quiet)
			}
		}
	}
	side := code.Size + 2*quiet
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %d %d" shape-rendering="crispEdges"><rect width="100%%" height="100%%" fill="#fff"/><path d="%s" fill="#000"/></svg>`, side, side, path.String())
}
