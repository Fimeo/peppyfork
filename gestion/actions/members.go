package actions

import (
	"context"
	"crypto/rand"
	"math/big"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/models"
)

// CreateAccount opens an account with a temporary password, which the welcome email gives out...
func CreateAccount(ctx context.Context, user models.User, sendWelcome bool) (models.User, error) {
	password := TemporaryPassword()
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return user, err
	}
	user.Password = hashed
	if user.Role == "" {
		user.Role = models.Member
	}
	user.Status = "active"
	if err := model.Create(ctx, &user); err != nil {
		return user, err
	}
	if !sendWelcome {
		return user, nil
	}
	return user, Notify(ctx, "welcome", user, map[string]string{"nom": user.LastName, "email": user.Email, "mot_de_passe": password})
}

// ResetPassword gives the account a new temporary password and emails it...
func ResetPassword(ctx context.Context, user models.User) error {
	if err := RequireTemplate(ctx, "password_reset"); err != nil {
		return err
	}
	password := TemporaryPassword()
	hashed, err := hash.Make(ctx, password)
	if err != nil {
		return err
	}
	// The new hash ends the member's web sessions, whose fingerprint no longer matches; their API
	// tokens go too...
	if err := model.Update(ctx, &user, db.Values{"password": hashed}); err != nil {
		return err
	}
	if err := models.RevokeAPITokens(ctx, user.ID); err != nil {
		return err
	}
	return Notify(ctx, "password_reset", user, map[string]string{"mot_de_passe": password})
}

func TemporaryPassword() string {
	const letters = "abcdefghjkmnpqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789"
	var b strings.Builder
	for range 10 {
		n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(letters))))
		b.WriteByte(letters[n.Int64()])
	}
	return b.String()
}

// NormalizeIBAN strips the spaces from an IBAN and checks its mod-97 key...
func NormalizeIBAN(raw string) (string, bool) {
	iban := strings.ToUpper(strings.Join(strings.Fields(raw), ""))
	if len(iban) < 15 || len(iban) > 34 {
		return "", false
	}
	rearranged := iban[4:] + iban[:4]
	remainder := 0
	for _, c := range rearranged {
		switch {
		case c >= '0' && c <= '9':
			remainder = (remainder*10 + int(c-'0')) % 97
		case c >= 'A' && c <= 'Z':
			remainder = (remainder*100 + int(c-'A'+10)) % 97
		default:
			return "", false
		}
	}
	return iban, remainder == 1
}

// ArchiveMember closes a member's account: their upcoming bookings are cancelled (freeing spots for
// the waitlist) and their formulas end today, at the payment provider too, commitment or not.
// Payments still owed stay on their file...
func ArchiveMember(ctx context.Context, member models.User) (bookings, subscriptions int, err error) {
	err = db.Transaction(ctx, func(ctx context.Context) error {
		upcoming, err := model.Query[models.Booking]().WhereEq("user_id", member.ID).
			WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).
			WhereRaw("class_id in (select id from classes where starts_at > ?)", date.Now(ctx)).Get(ctx)
		if err != nil {
			return err
		}
		for _, booking := range upcoming {
			if err := CancelBooking(ctx, booking, false, false); err != nil {
				return err
			}
		}
		running, err := model.Query[models.Subscription]().WhereEq("user_id", member.ID).
			WhereIn("status", []models.SubscriptionStatus{models.Pending, models.Active, models.Paused, models.PastDue}).Get(ctx)
		if err != nil {
			return err
		}
		today, err := boxToday(ctx)
		if err != nil {
			return err
		}
		for _, sub := range running {
			if err := CancelSubscription(ctx, sub, today, true); err != nil {
				return err
			}
		}
		bookings, subscriptions = len(upcoming), len(running)
		if err := models.RevokeAPITokens(ctx, member.ID); err != nil {
			return err
		}
		return model.Update(ctx, &member, db.Values{"status": "archived"})
	})
	return bookings, subscriptions, err
}
