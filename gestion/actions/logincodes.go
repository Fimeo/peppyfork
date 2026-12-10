package actions

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/sms"

	"app/models"
)

const (
	loginCodeLifetime = 10 * time.Minute
	loginCodeTries    = 5
)

// SendLoginCode sends the member a fresh six-digit code to sign in with, by email or text message,
// replacing any code sent before.
func SendLoginCode(ctx context.Context, member models.User, channel string) error {
	var phone string
	if channel == models.CodeBySMS {
		var err error
		if phone, err = MobileNumber(member.Phone); err != nil {
			return refuse("Aucun numéro de portable valide n'est enregistré sur ce compte : demande le code par e-mail.")
		}
	} else if err := RequireTemplate(ctx, "login_code"); err != nil {
		return refuse("La box n'envoie pas de code par e-mail : connecte-toi avec ton mot de passe.")
	}

	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return err
	}
	code := fmt.Sprintf("%06d", n.Int64())
	now := date.Now(ctx)
	err = db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.LoginCode]().WhereEq("user_id", member.ID).WhereNull("used_at").
			Update(ctx, db.Values{"used_at": now}); err != nil {
			return err
		}
		return model.Create(ctx, &models.LoginCode{UserID: member.ID, Channel: channel,
			CodeHash: models.HashLoginCode(member.ID, code), ExpiresAt: now.Add(loginCodeLifetime)})
	})
	if err != nil {
		return err
	}

	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	minutes := strconv.Itoa(int(loginCodeLifetime.Minutes()))
	slog.InfoContext(ctx, "Login code sent.", "user_id", member.ID, "channel", channel)
	if channel == models.CodeBySMS {
		return sms.To(phone).Queue(ctx, fmt.Sprintf("%s : ton code de connexion est %s. Il expire dans %s min.", box.Name, code, minutes))
	}
	tpl, err := templateFor(ctx, "login_code")
	if err != nil {
		return err
	}
	return queueEmail(ctx, box, tpl, &member.ID, member.Email, member.FirstName, map[string]string{"code": code, "minutes": minutes})
}

// UseLoginCode checks the code the member typed against their latest one, which then can't be used
// again. Too many wrong tries spend it.
func UseLoginCode(ctx context.Context, member models.User, code string) (bool, error) {
	now := date.Now(ctx)
	found, err := model.Query[models.LoginCode]().WhereEq("user_id", member.ID).WhereNull("used_at").
		WhereGt("expires_at", now).Latest("id").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	// The try is spent in the database before the code is compared, in one statement, so parallel
	// tries can't each read the same count and get past the limit...
	hashes, err := db.Select[string](ctx, `update login_codes set attempts = attempts + 1,
		used_at = case when attempts + 1 >= ? then ? else used_at end
		where id = ? and used_at is null and attempts < ? returning code_hash`, loginCodeTries, now, found.ID, loginCodeTries)
	if err != nil || len(hashes) == 0 {
		return false, err
	}
	typed := models.HashLoginCode(member.ID, strings.TrimSpace(code))
	if subtle.ConstantTimeCompare([]byte(typed), []byte(hashes[0])) != 1 {
		return false, nil
	}
	spent, err := db.Table("login_codes").WhereEq("id", found.ID).WhereNull("used_at").Update(ctx, db.Values{"used_at": now})
	return spent == 1, err
}

// MobileNumber turns a member's phone as the desk typed it into an international number, French
// numbers written from 0 included.
func MobileNumber(phone string) (string, error) {
	digits := strings.NewReplacer(" ", "", ".", "", "-", "").Replace(strings.TrimSpace(phone))
	if len(digits) == 10 && strings.HasPrefix(digits, "0") {
		digits = "+33" + digits[1:]
	}
	if strings.HasPrefix(digits, "0033") {
		digits = "+" + digits[2:]
	}
	return sms.Normalize(digits)
}
