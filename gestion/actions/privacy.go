package actions

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"app/models"
)

// AnonymiseMember erases an archived member's personal data, at their request or once the box no
// longer needs it: contact details, bank details, health certificate, the team's notes, photo tags,
// the emails sent to them and what the history kept of them. What the law makes the box keep stays:
// the invoices with the name they were issued to, and the payments and bookings, no longer tied to
// anyone who can be recognised...
func AnonymiseMember(ctx context.Context, member models.User) error {
	if member.Status != "archived" {
		return refuse("Archive d'abord le compte : ses réservations et formules en cours doivent être closes")
	}
	password, err := hash.Make(ctx, TemporaryPassword()+TemporaryPassword())
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := db.Exec(ctx, `update audit_logs set changes = null where
			(entity_type = 'user' and entity_id = ?)
			or (entity_type = 'member_note' and entity_id in (select id from member_notes where member_id = ?))
			or (entity_type = 'prospect' and entity_id in (select id from prospects where user_id = ?))`,
			member.ID, member.ID, member.ID); err != nil {
			return err
		}
		statements := []string{
			`delete from member_notes where member_id = ?`,
			`delete from media_tags where user_id = ?`,
			`delete from login_codes where user_id = ?`,
			`delete from api_tokens where user_id = ?`,
			`update sent_emails set to_email = '', subject = '', body = '', error = '' where user_id = ?`,
			`update prospects set first_name = 'Ancien', last_name = 'prospect', email = '', phone = '', notes = '',
				goal = '', lost_reason = '' where user_id = ?`,
		}
		for _, statement := range statements {
			if _, err := db.Exec(ctx, statement, member.ID); err != nil {
				return err
			}
		}
		_, err := db.Table("users").WhereEq("id", member.ID).Update(ctx, db.Values{
			"first_name": "Ancien", "last_name": fmt.Sprintf("adhérent %d", member.ID),
			"email": fmt.Sprintf("anonyme-%d@invalid.local", member.ID), "password": password, "remember_token": nil,
			"phone": "", "birthdate": nil, "address": "", "zip": "", "city": "", "emergency_contact": "",
			"iban": nil, "iban_last4": "", "bic": "", "iban_holder": "", "sepa_mandate_at": nil,
			"payment_mandate_ref": "", "medical_certificate_until": nil, "notes": "", "source": "",
			"photo_tags_refused": true, "updated_at": date.Now(ctx),
		})
		if err != nil {
			return err
		}
		if err := Record(ctx, "updated", "member", member.ID, "Données personnelles effacées", nil); err != nil {
			return err
		}
		slog.InfoContext(ctx, "Member personal data erased.", "user_id", member.ID)
		return nil
	})
}

// PurgePersonalData forgets what the box keeps only for a while: login codes once expired, and
// the text of the emails sent more than two years ago.
func PurgePersonalData(ctx context.Context) (int64, error) {
	now := date.Now(ctx)
	codes, err := db.Table("login_codes").WhereLt("expires_at", now.Add(-24*time.Hour)).Delete(ctx)
	if err != nil {
		return 0, err
	}
	emails, err := db.Table("sent_emails").WhereLt("created_at", now.AddDate(-2, 0, 0)).WhereNe("body", "").
		Update(ctx, db.Values{"body": ""})
	return codes + emails, err
}
