package actions

import (
	"context"
	"crypto/rand"
	"math/big"
	"strings"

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
	if err := model.Update(ctx, &user, db.Values{"password": hashed}); err != nil {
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
