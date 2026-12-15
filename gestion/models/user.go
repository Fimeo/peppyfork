package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/mail"
	"go.laravel.com/model"
)

type Role string

const (
	Owner  Role = "owner"
	Admin  Role = "admin"
	Coach  Role = "coach"
	Member Role = "member"
)

type User struct {
	ID                      int64                    `json:"id"`
	FirstName               string                   `json:"first_name"`
	LastName                string                   `json:"last_name" db:",default"`
	Email                   string                   `json:"email"`
	EmailVerifiedAt         *time.Time               `json:"email_verified_at"`
	Password                string                   `json:"-" db:",default"`
	RememberToken           *string                  `json:"-"`
	Role                    Role                     `json:"role" db:",default"`
	Status                  string                   `json:"status" db:",default"`
	Phone                   string                   `json:"phone" db:",default"`
	Birthdate               *date.Date               `json:"birthdate"`
	Address                 string                   `json:"address" db:",default"`
	Zip                     string                   `json:"zip" db:",default"`
	City                    string                   `json:"city" db:",default"`
	EmergencyContact        string                   `json:"emergency_contact" db:",default"`
	IBAN                    *crypt.Encrypted[string] `json:"-" db:"iban"`
	IBANLast4               string                   `json:"iban_last4" db:"iban_last4,default"`
	BIC                     string                   `json:"bic" db:"bic,default"`
	IBANHolder              string                   `json:"iban_holder" db:"iban_holder,default"`
	SepaMandateAt           *time.Time               `json:"sepa_mandate_at"`
	PaymentProvider         string                   `json:"payment_provider" db:",default"`
	PaymentCustomerRef      string                   `json:"payment_customer_ref" db:",default"`
	PaymentMandateRef       string                   `json:"-" db:",default"`
	MedicalCertificateUntil *date.Date               `json:"medical_certificate_until"`
	Notes                   string                   `json:"notes" db:",default"`
	Source                  string                   `json:"source" db:",default"`
	HourlyRateCents         int64                    `json:"hourly_rate_cents" db:",default"`
	Color                   string                   `json:"color" db:",default"`
	LastLoginAt             *time.Time               `json:"last_login_at"`
	PhotoTagsRefused        bool                     `json:"photo_tags_refused" db:",default"`
	CreatedAt               time.Time                `json:"created_at"`
	UpdatedAt               time.Time                `json:"updated_at"`

	Subscriptions []Subscription `json:"subscriptions,omitzero" model:"has_many"`
}

// CurrentUser is nil outside a signed-in request: in jobs, scheduled tasks and the payment webhooks...
func CurrentUser(ctx context.Context) *User {
	if auth.ID(ctx) == "" {
		return nil
	}
	return auth.User[User](ctx)
}

func (u User) Name() string {
	return strings.TrimSpace(u.FirstName + " " + u.LastName)
}

// ShortName is how members see each other: a first name and the initial of the last one.
func (u User) ShortName() string {
	if u.LastName == "" {
		return u.FirstName
	}
	return u.FirstName + " " + string([]rune(u.LastName)[:1]) + "."
}

func (u User) MailAddress() mail.Address {
	return mail.Address{Name: u.Name(), Email: u.Email}
}

// Card is all that members and coaches may see of someone else on the team: their name and
// colour, never their contact details, pay or notes.
func (u *User) Card() *User {
	if u == nil {
		return nil
	}
	return &User{ID: u.ID, FirstName: u.FirstName, LastName: u.LastName, Role: u.Role, Status: u.Status, Color: u.Color}
}

func (u User) IsStaff() bool {
	return u.Role == Owner || u.Role == Admin || u.Role == Coach
}

func (u User) IsAdmin() bool {
	return u.Role == Owner || u.Role == Admin
}

func (u User) AuditLabel() string { return u.Name() }

// Users lets active accounts sign in: the team reaches the back office, members their own space...
func (u User) AuthIdentifier() string { return strconv.FormatInt(u.ID, 10) }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}
	return *u.RememberToken
}

type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("status", "active").Find(ctx, id)
	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, email string) (*User, error) {
	user, err := model.Query[User]().WhereEq("status", "active").WhereEq("email", strings.ToLower(email)).First(ctx)
	return auth.Found(&user, err)
}

func ActiveStaff(q *model.Builder[User]) *model.Builder[User] {
	return q.WhereIn("role", []Role{Owner, Admin, Coach}).WhereEq("status", "active")
}

func Members(q *model.Builder[User]) *model.Builder[User] {
	return q.WhereEq("role", Member)
}

func ManageBox() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin() {
			return auth.Deny("Réservé aux gérants et administrateurs.")
		}
		return nil
	}
}

func WorkAtBox() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsStaff() || user.Status != "active" {
			return auth.Deny("Accès réservé à l'équipe de la box.")
		}
		return nil
	}
}

func ManageStaff(target *User) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if !user.IsAdmin() {
			return auth.Deny("Réservé aux gérants et administrateurs.")
		}
		if target != nil && target.Role == Owner && user.Role != Owner {
			return auth.Deny("Seul le gérant peut modifier son propre compte.")
		}
		if target != nil && target.Role == Admin && target.ID != user.ID && user.Role != Owner {
			return auth.Deny("Seul le gérant peut modifier le compte d'un administrateur.")
		}
		return nil
	}
}

// ViewCoachHours lets coaches see their own hours and admins everyone's...
func ViewCoachHours(coachID int64) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.IsAdmin() || user.ID == coachID)
	}
}
