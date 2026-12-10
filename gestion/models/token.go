package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"time"

	"go.laravel.com/model"
)

// APIToken lets a member use the REST API from one device. The token itself is shown once, when it
// is issued: only its hash is stored.
type APIToken struct {
	ID         int64      `json:"id"`
	UserID     int64      `json:"user_id"`
	Name       string     `json:"name" db:",default"`
	TokenHash  string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (APIToken) TableName() string { return "api_tokens" }

// IssueAPIToken creates a token for the member's device and returns its plain value.
func IssueAPIToken(ctx context.Context, user User, device string) (string, error) {
	secret := make([]byte, 30)
	if _, err := rand.Read(secret); err != nil {
		return "", err
	}
	plain := "bx_" + base64.RawURLEncoding.EncodeToString(secret)
	token := APIToken{UserID: user.ID, Name: device, TokenHash: HashAPIToken(plain)}
	return plain, model.Create(ctx, &token)
}

// APITokenIdleLimit ends a token its device has not used for this long, so a lost phone does not
// keep the account open forever.
const APITokenIdleLimit = 90 * 24 * time.Hour

// RevokeAPITokens signs the member out of the API on every device: after a password change or
// reset, and when their account is archived.
func RevokeAPITokens(ctx context.Context, userID int64) error {
	_, err := model.Query[APIToken]().WhereEq("user_id", userID).Delete(ctx)
	return err
}

func HashAPIToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))
	return hex.EncodeToString(sum[:])
}

const (
	CodeByEmail = "email"
	CodeBySMS   = "sms"
)

// LoginCode is a one-time code sent to a member by email or text message, to sign in without their
// password. Only its hash is kept.
type LoginCode struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Channel   string     `json:"channel"`
	CodeHash  string     `json:"-"`
	Attempts  int64      `json:"attempts" db:",default"`
	ExpiresAt time.Time  `json:"expires_at"`
	UsedAt    *time.Time `json:"used_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// HashLoginCode ties the code to its member, so the same six digits hash differently for each.
func HashLoginCode(userID int64, code string) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%d:%s", userID, code))
	return hex.EncodeToString(sum[:])
}
