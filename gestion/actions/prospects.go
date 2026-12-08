package actions

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrTrialClassUnavailable = refuse("Ce créneau n'est plus proposé pour un essai : choisis-en un autre")
	ErrTrialNeedsPhone       = refuse("Il faut un numéro de téléphone pour réserver une séance d'essai")
)

// TrialClasses are the classes a newcomer may pick for a trial: open to trials, published, not
// cancelled, far enough ahead for the team to get ready, within the next two weeks. Each one
// carries its count of booked people...
func TrialClasses(ctx context.Context) (*model.Builder[models.Class], error) {
	box, err := models.Box(ctx)
	if err != nil {
		return nil, err
	}
	now := date.Now(ctx)
	from := now.Add(time.Duration(max(box.BookingClosesMinutes, 60)) * time.Minute)
	until := box.PlanningVisibleUntil(now)
	if limit := now.AddDate(0, 0, 14); limit.Before(until) {
		until = limit
	}
	return model.Query[models.Class]().With("class_type").
		WithCountQuery("bookings", func(q *model.Builder[models.Booking]) *model.Builder[models.Booking] {
			return q.WhereEq("status", models.Booked)
		}).
		WhereNull("cancelled_at").
		WhereRaw("class_type_id in (select id from class_types where open_to_trials and not archived)").
		WhereGe("starts_at", from).WhereLt("starts_at", until).
		OrderBy("starts_at"), nil
}

// RequestTrial records what someone sent from the public trial form: a new prospect, or the one
// already followed under the same e-mail, and the trial they picked, if any. They hear back by
// e-mail, and the box's managers are told...
func RequestTrial(ctx context.Context, in models.Prospect, classID *int64) (models.Prospect, *models.Booking, error) {
	var prospect models.Prospect
	var booking *models.Booking
	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		if prospect, err = upsertFormProspect(ctx, in); err != nil {
			return err
		}
		if classID == nil {
			return nil
		}
		trials, err := TrialClasses(ctx)
		if err != nil {
			return err
		}
		class, err := trials.WhereEq("id", *classID).First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return ErrTrialClassUnavailable
		}
		if err != nil {
			return err
		}
		b, err := BookTrial(ctx, &prospect, class, false)
		booking = &b
		return err
	})
	if err != nil {
		return prospect, nil, err
	}
	return prospect, booking, announceProspect(ctx, prospect, booking)
}

func upsertFormProspect(ctx context.Context, in models.Prospect) (models.Prospect, error) {
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	existing, err := model.Query[models.Prospect]().WhereEq("email", in.Email).
		WhereIn("status", models.OpenProspectStatuses).Latest("id").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		in.Source, in.Status, in.ConsentAt = models.SourceForm, models.ProspectNew, new(date.Now(ctx))
		return in, model.Create(ctx, &in)
	}
	if err != nil {
		return existing, err
	}
	notes := existing.Notes
	if in.Goal != "" && in.Goal != existing.Goal {
		notes = strings.TrimSpace(notes + "\n\nNouvelle demande par le formulaire : " + in.Goal)
	}
	return existing, model.Update(ctx, &existing, db.Values{"first_name": in.FirstName, "last_name": in.LastName,
		"phone": in.Phone, "level": in.Level, "notes": notes, "consent_at": date.Now(ctx)})
}

// BookTrial books a trial session for a prospect, on their account: the one already tied to them,
// the one with their e-mail, or a new one. A trial always needs a phone to reach the person...
func BookTrial(ctx context.Context, prospect *models.Prospect, class models.Class, force bool) (models.Booking, error) {
	if strings.TrimSpace(prospect.Phone) == "" {
		return models.Booking{}, ErrTrialNeedsPhone
	}
	box, err := models.Box(ctx)
	if err != nil {
		return models.Booking{}, err
	}
	var booking models.Booking
	err = db.Transaction(ctx, func(ctx context.Context) error {
		member, err := prospectAccount(ctx, *prospect)
		if err != nil {
			return err
		}
		if err := model.Update(ctx, prospect, db.Values{"user_id": member.ID}); err != nil {
			return err
		}
		booking, err = AddGuest(ctx, class, member, Guest{Kind: "trial", PriceCents: box.TrialPriceCents, Method: "card"}, force)
		if err != nil {
			return err
		}
		fresh, err := model.Find[models.Prospect](ctx, prospect.ID)
		*prospect = fresh
		return err
	})
	return booking, err
}

// prospectAccount never changes an existing account's details from what a stranger typed: it only
// fills in a missing phone number...
func prospectAccount(ctx context.Context, p models.Prospect) (models.User, error) {
	if p.UserID != nil {
		return model.Find[models.User](ctx, *p.UserID)
	}
	if p.Email != "" {
		member, err := model.Query[models.User]().WhereEq("email", strings.ToLower(p.Email)).First(ctx)
		if err == nil {
			if member.Phone == "" {
				err = model.Update(ctx, &member, db.Values{"phone": p.Phone})
			}
			return member, err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return member, err
		}
	}
	return CreateAccount(ctx, models.User{FirstName: p.FirstName, LastName: p.LastName, Email: strings.ToLower(p.Email),
		Phone: p.Phone, Source: "Séance d'essai"}, false)
}

// trialBooked moves the person's prospect to "essai réservé" whenever a trial is booked for them,
// from the form, the prospects page or the class page. A trial booked at the desk for someone the
// pipeline doesn't know yet, and who never had a formula, opens a prospect...
func trialBooked(ctx context.Context, member models.User, booking models.Booking) error {
	prospect, err := model.Query[models.Prospect]().
		WhereRaw("(user_id = ? or (user_id is null and email <> '' and email = ?))", member.ID, strings.ToLower(member.Email)).
		WhereNe("status", models.ProspectConverted).Latest("id").First(ctx)
	if err == nil {
		values := db.Values{"user_id": member.ID, "booking_id": booking.ID}
		if prospect.Status != models.ProspectTrialDone {
			values["status"] = models.ProspectTrialBooked
		}
		return model.Update(ctx, &prospect, values)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	known, err := model.Query[models.Prospect]().WhereEq("user_id", member.ID).Exists(ctx)
	if err != nil || known {
		return err
	}
	subscribed, err := model.Query[models.Subscription]().WhereEq("user_id", member.ID).Exists(ctx)
	if err != nil || subscribed {
		return err
	}
	p := models.Prospect{FirstName: member.FirstName, LastName: member.LastName, Email: member.Email, Phone: member.Phone,
		Source: models.SourceDesk, Status: models.ProspectTrialBooked, UserID: &member.ID, BookingID: &booking.ID}
	return model.Create(ctx, &p)
}

// TrialAttended moves the prospect whose trial this was to "essai fait"...
func TrialAttended(ctx context.Context, booking models.Booking) error {
	if booking.Kind != "trial" {
		return nil
	}
	prospects, err := model.Query[models.Prospect]().WhereEq("booking_id", booking.ID).
		WhereIn("status", []models.ProspectStatus{models.ProspectNew, models.ProspectContacted, models.ProspectTrialBooked}).Get(ctx)
	if err != nil {
		return err
	}
	for _, p := range prospects {
		if err := model.Update(ctx, &p, db.Values{"status": models.ProspectTrialDone}); err != nil {
			return err
		}
	}
	return nil
}

// convertProspects marks the member's prospects converted once they take a formula; a trial
// formula is still a trial, not a conversion...
func convertProspects(ctx context.Context, member models.User, offer models.Offer) error {
	if offer.Kind == models.Trial {
		return nil
	}
	prospects, err := model.Query[models.Prospect]().
		WhereRaw("(user_id = ? or (user_id is null and email <> '' and email = ?))", member.ID, strings.ToLower(member.Email)).
		WhereNe("status", models.ProspectConverted).Get(ctx)
	if err != nil {
		return err
	}
	for _, p := range prospects {
		if err := model.Update(ctx, &p, db.Values{"status": models.ProspectConverted, "converted_at": date.Now(ctx),
			"user_id": member.ID, "lost_reason": ""}); err != nil {
			return err
		}
	}
	return nil
}

func announceProspect(ctx context.Context, p models.Prospect, booking *models.Booking) error {
	trial := "On te rappelle très vite pour choisir ensemble le créneau de ta séance d'essai."
	staffTrial := "pas de créneau choisi"
	if booking != nil {
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		class, err := model.Query[models.Class]().With("class_type").Find(ctx, booking.ClassID)
		if err != nil {
			return err
		}
		v := classVars(ctx, class, box)
		staffTrial = v["cours"] + " le " + v["date"] + " à " + v["heure"]
		trial = "Ta séance d'essai est réservée : " + staffTrial + ". Arrive 10 minutes avant, en tenue de sport, avec une bouteille d'eau."
	}
	if err := NotifyAddress(ctx, "trial_request", p.UserID, p.Email, p.FirstName, map[string]string{"essai": trial}); err != nil {
		return err
	}
	admins, err := model.Query[models.User]().Scope(models.ActiveStaff).WhereIn("role", []models.Role{models.Owner, models.Admin}).Get(ctx)
	if err != nil {
		return err
	}
	for _, admin := range admins {
		if err := Notify(ctx, "new_prospect", admin, map[string]string{"nom": p.Name(), "email": p.Email, "telephone": p.Phone,
			"essai": staffTrial, "lien": appURL(ctx, "/prospects")}); err != nil {
			return err
		}
	}
	return nil
}
