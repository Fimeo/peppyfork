package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrClassCancelled = refuse("Ce cours est annulé")
	ErrAlreadyBooked  = refuse("Cette personne est déjà inscrite à ce cours")
	ErrNoSubscription = refuse("Aucun abonnement valide pour ce cours : inscris-la de force ou ajoute une formule")
	ErrClassFull      = refuse("Le cours est complet")

	// What a member booking on their own reads instead of the front desk's wording...
	ErrAlreadyBookedSelf  = refuse("Tu es déjà inscrit à ce cours")
	ErrNoSubscriptionSelf = refuse("Tu n'as pas de formule valide pour ce cours : passe à l'accueil ou choisis une formule")
)

type BookOptions struct {
	// Force books past the capacity, the subscription and its booking rules, as the front desk may...
	Force bool
	// SelfService is a member booking on their own: the box's booking window applies too...
	SelfService bool
	// OnSite is a member booking as they check in at the box: being already there, the booking
	// window's closing before the class doesn't hold them back, the formula and capacity still do...
	OnSite bool
}

func (o BookOptions) refusal(desk, self error) error {
	if o.SelfService {
		return self
	}
	return desk
}

// BookMember signs a member up for a class, or puts them on its waitlist when it is full...
func BookMember(ctx context.Context, class models.Class, member models.User, opts BookOptions) (models.Booking, error) {
	var booking models.Booking

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockClass(ctx, class.ID)
		if err != nil {
			return err
		}
		if locked.IsCancelled() {
			return ErrClassCancelled
		}
		existing, err := model.Query[models.Booking]().
			WhereEq("class_id", class.ID).WhereEq("user_id", member.ID).
			WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).First(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		if existing.ID != 0 {
			// A forced booking lets a waitlisted member in past the capacity...
			if existing.Status != models.Waitlisted || !opts.Force {
				return opts.refusal(ErrAlreadyBooked, ErrAlreadyBookedSelf)
			}
			if err := model.Update(ctx, &existing, db.Values{"status": models.Booked, "waitlist_position": nil, "forced": true}); err != nil {
				return err
			}
			if existing.SubscriptionID != nil {
				if _, err := model.Query[models.Subscription]().WhereEq("id", *existing.SubscriptionID).WhereNotNull("sessions_left").
					Decrement(ctx, "sessions_left", 1); err != nil {
					return err
				}
			}
			booking = existing
			return Notify(ctx, "waitlist_promoted", member, classVars(ctx, locked, box))
		}
		day := date.Of(locked.StartsAt.In(box.Location()))

		sub, err := subscriptionFor(ctx, member.ID, day)
		if err != nil {
			return err
		}
		if opts.SelfService && !opts.OnSite {
			if err := checkBookingWindow(ctx, locked, box); err != nil {
				return err
			}
		}
		if !opts.Force {
			if err := checkSuspension(ctx, member, opts.SelfService); err != nil {
				return err
			}
			if sub == nil {
				return opts.refusal(ErrNoSubscription, ErrNoSubscriptionSelf)
			}
			if err := checkBookingRules(ctx, *sub, member.ID, locked.StartsAt, box, 0); err != nil {
				return err
			}
			if err := checkBan(ctx, member, box, opts.SelfService); err != nil {
				return err
			}
		}

		booked, err := bookedCount(ctx, class.ID)
		if err != nil {
			return err
		}
		booking = models.Booking{ClassID: class.ID, UserID: &member.ID, Kind: "member", Status: models.Booked, Forced: opts.Force}
		if creator := models.CurrentUser(ctx); creator != nil {
			booking.CreatedBy = &creator.ID
		}
		if sub != nil {
			booking.SubscriptionID = &sub.ID
		}
		if booked >= locked.Capacity && !opts.Force {
			if !box.WaitlistEnabled {
				return ErrClassFull
			}
			position, err := nextWaitlistPosition(ctx, class.ID)
			if err != nil {
				return err
			}
			booking.Status = models.Waitlisted
			booking.WaitlistPosition = &position
		}
		booking.User = &member
		booking.Class = &locked
		if err := saveRebooking(ctx, &booking); err != nil {
			return err
		}
		if booking.Status == models.Booked && sub != nil && sub.SessionsLeft != nil {
			if err := model.Decrement(ctx, sub, "sessions_left", 1); err != nil {
				return err
			}
		}
		if booking.Status == models.Booked {
			return Notify(ctx, "booking_confirmed", member, classVars(ctx, locked, box))
		}
		return nil
	})

	return booking, err
}

// saveRebooking books a member who cancelled the class in time on their cancelled row again, so
// the class lists them once. A late cancellation keeps its row: it counted a session.
func saveRebooking(ctx context.Context, booking *models.Booking) error {
	old, err := model.Query[models.Booking]().WhereEq("class_id", booking.ClassID).WhereEq("user_id", *booking.UserID).
		WhereEq("status", models.Cancelled).Latest("id").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Create(ctx, booking)
	}
	if err != nil {
		return err
	}
	err = model.Update(ctx, &old, db.Values{"status": booking.Status, "subscription_id": booking.SubscriptionID,
		"kind": booking.Kind, "forced": booking.Forced, "created_by": booking.CreatedBy, "waitlist_position": booking.WaitlistPosition,
		"cancelled_at": nil, "attendance": nil, "checked_in_at": nil, "checkin_method": nil})
	old.User, old.Class = booking.User, booking.Class
	*booking = old
	return err
}

type Guest struct {
	Kind       string // dropin or trial
	PriceCents int64
	Paid       bool
	Method     string
}

// AddGuest books a drop-in or a trial session for a member account (so the box can reach them),
// outside any subscription, and records what they paid...
func AddGuest(ctx context.Context, class models.Class, member models.User, guest Guest, force bool) (models.Booking, error) {
	var booking models.Booking

	err := db.Transaction(ctx, func(ctx context.Context) error {
		var err error
		booking, err = bookGuest(ctx, class, member, guest, force)
		if err != nil || guest.PriceCents == 0 {
			return err
		}
		label := "Drop-in"
		if guest.Kind == "trial" {
			label = "Séance d'essai"
		}
		payment := models.Payment{
			UserID: &member.ID, BookingID: &booking.ID, Label: label + " · " + member.Name(), AmountCents: guest.PriceCents,
			Status: "pending", Method: guest.Method,
		}
		if guest.Paid {
			payment.Status = "paid"
			payment.PaidAt = new(date.Now(ctx))
		}
		return model.Create(ctx, &payment)
	})

	return booking, err
}

// bookGuest books a drop-in or a trial session, its payment being the caller's business...
func bookGuest(ctx context.Context, class models.Class, member models.User, guest Guest, force bool) (models.Booking, error) {
	var booking models.Booking

	err := db.Transaction(ctx, func(ctx context.Context) error {
		locked, err := lockClass(ctx, class.ID)
		if err != nil {
			return err
		}
		if locked.IsCancelled() {
			return ErrClassCancelled
		}
		taken, err := model.Query[models.Booking]().
			WhereEq("class_id", class.ID).WhereEq("user_id", member.ID).
			WhereIn("status", []models.BookingStatus{models.Booked, models.Waitlisted}).Exists(ctx)
		if err != nil {
			return err
		}
		if taken {
			return ErrAlreadyBooked
		}
		booked, err := bookedCount(ctx, class.ID)
		if err != nil {
			return err
		}
		if booked >= locked.Capacity && !force {
			return ErrClassFull
		}

		booking = models.Booking{
			ClassID: class.ID, UserID: &member.ID, Kind: guest.Kind, Status: models.Booked, Forced: force,
			GuestName: member.Name(), GuestEmail: member.Email, GuestPhone: member.Phone,
			PriceCents: guest.PriceCents, Paid: guest.Paid,
		}
		if creator := models.CurrentUser(ctx); creator != nil {
			booking.CreatedBy = &creator.ID
		}
		booking.User = &member
		if err := model.Create(ctx, &booking); err != nil {
			return err
		}
		if guest.Kind == "trial" {
			return trialBooked(ctx, member, booking)
		}
		return nil
	})

	return booking, err
}

// CancelOwnBooking is a member cancelling their own booking, before the class starts. It tells
// whether the cancellation came late, so the session counts.
func CancelOwnBooking(ctx context.Context, booking models.Booking, member models.User) (late bool, err error) {
	if booking.UserID == nil || *booking.UserID != member.ID || !booking.IsActive() {
		return false, &db.NotFoundError{Table: "bookings"}
	}
	class, err := model.Find[models.Class](ctx, booking.ClassID)
	if err != nil {
		return false, err
	}
	if !class.StartsAt.After(date.Now(ctx)) {
		return false, refuse("Ce cours a déjà commencé")
	}
	if booking.Status == models.Booked {
		if late, err = IsLateCancellation(ctx, class); err != nil {
			return false, err
		}
	}
	return late, CancelBooking(ctx, booking, late, false)
}

// CancelBooking frees a spot, gives the session back unless it is a late cancellation, and
// promotes the first person on the waitlist...
func CancelBooking(ctx context.Context, booking models.Booking, late bool, notify bool) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		class, err := lockClass(ctx, booking.ClassID)
		if err != nil {
			return err
		}
		// Read again under the class lock, so a second cancellation of the same booking gives nothing back...
		booking, err := model.Find[models.Booking](ctx, booking.ID)
		if err != nil {
			return err
		}
		if !booking.IsActive() {
			return nil
		}
		wasBooked := booking.Status == models.Booked
		status := models.Cancelled
		if late && wasBooked {
			status = models.LateCancel
		}
		if err := model.Update(ctx, &booking, db.Values{"status": status, "cancelled_at": date.Now(ctx), "waitlist_position": nil}); err != nil {
			return err
		}

		box, err := models.Box(ctx)
		if err != nil {
			return err
		}
		refund := wasBooked && booking.SubscriptionID != nil && (status == models.Cancelled || !box.LateCancelUsesSession)
		if refund {
			if _, err := model.Query[models.Subscription]().WhereEq("id", *booking.SubscriptionID).WhereNotNull("sessions_left").
				Increment(ctx, "sessions_left", 1); err != nil {
				return err
			}
		}

		if notify && booking.UserID != nil {
			member, err := model.Find[models.User](ctx, *booking.UserID)
			if err != nil {
				return err
			}
			if err := Notify(ctx, "booking_cancelled", member, classVars(ctx, class, box)); err != nil {
				return err
			}
		}
		if wasBooked && class.StartsAt.After(date.Now(ctx)) {
			return PromoteWaitlist(ctx, class)
		}
		return nil
	})
}

// PromoteWaitlist moves people from the waitlist into the class while spots are free. Each member
// is checked again as when booking: someone whose formula has since ended, run out or hit its quota
// keeps their place in line and the spot goes to the next one...
func PromoteWaitlist(ctx context.Context, class models.Class) error {
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	day := date.Of(class.StartsAt.In(box.Location()))
	skipped := []int64{0}
	for {
		booked, err := bookedCount(ctx, class.ID)
		if err != nil || booked >= class.Capacity {
			return err
		}
		next, err := model.Query[models.Booking]().With("user").
			WhereEq("class_id", class.ID).WhereEq("status", models.Waitlisted).WhereNotIn("id", skipped).
			OrderBy("waitlist_position").OrderBy("id").First(ctx)
		if errors.Is(err, sql.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		values := db.Values{"status": models.Booked, "waitlist_position": nil}
		var sub *models.Subscription
		if next.Kind == "member" && next.UserID != nil {
			sub, err = subscriptionFor(ctx, *next.UserID, day)
			if err != nil {
				return err
			}
			if sub == nil {
				skipped = append(skipped, next.ID)
				continue
			}
			err = checkBookingRules(ctx, *sub, *next.UserID, class.StartsAt, box, next.ID)
			if err == nil && next.User != nil {
				err = checkBan(ctx, *next.User, box, true)
			}
			if err == nil && next.User != nil {
				err = checkSuspension(ctx, *next.User, true)
			}
			var refusal Refusal
			if errors.As(err, &refusal) {
				skipped = append(skipped, next.ID)
				continue
			}
			if err != nil {
				return err
			}
			values["subscription_id"] = sub.ID
		}
		if err := model.Update(ctx, &next, values); err != nil {
			return err
		}
		if sub != nil && sub.SessionsLeft != nil {
			if err := model.Decrement(ctx, sub, "sessions_left", 1); err != nil {
				return err
			}
		}
		if next.User != nil {
			if err := Notify(ctx, "waitlist_promoted", *next.User, classVars(ctx, class, box)); err != nil {
				return err
			}
		}
	}
}

// IsLateCancellation tells whether cancelling now falls inside the box's cancellation delay...
func IsLateCancellation(ctx context.Context, class models.Class) (bool, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return false, err
	}
	limit := class.StartsAt.Add(-time.Duration(box.CancellationHours) * time.Hour)
	return date.Now(ctx).After(limit), nil
}

func lockClass(ctx context.Context, id int64) (models.Class, error) {
	return model.Query[models.Class]().With("class_type").LockForUpdate().Find(ctx, id)
}

func bookedCount(ctx context.Context, classID int64) (int64, error) {
	n, err := model.Query[models.Booking]().WhereEq("class_id", classID).WhereEq("status", models.Booked).Count(ctx)
	return int64(n), err
}

func nextWaitlistPosition(ctx context.Context, classID int64) (int64, error) {
	max, err := model.Query[models.Booking]().WhereEq("class_id", classID).WhereEq("status", models.Waitlisted).
		Max[*int64](ctx, "waitlist_position")
	if err != nil || max == nil {
		return 1, err
	}
	return *max + 1, nil
}

// subscriptionFor picks the member's subscription that covers day, preferring unlimited ones...
func subscriptionFor(ctx context.Context, userID int64, day date.Date) (*models.Subscription, error) {
	subs, err := model.Query[models.Subscription]().With("offer").
		WhereEq("user_id", userID).WhereIn("status", []models.SubscriptionStatus{models.Active, models.PastDue}).
		OrderBy("start_date").Get(ctx)
	if err != nil {
		return nil, err
	}
	var best *models.Subscription
	for i := range subs {
		if !subs[i].CoversDay(day) {
			continue
		}
		if best == nil || (best.SessionsLeft != nil && subs[i].SessionsLeft == nil) {
			best = &subs[i]
		}
	}
	return best, nil
}

// checkBookingRules applies the offer's rules: sessions per week or month, and how many
// classes the member may have booked ahead at once. except leaves out a booking being promoted...
func checkBookingRules(ctx context.Context, sub models.Subscription, userID int64, at time.Time, box models.BoxSettings, except int64) error {
	offer := sub.Offer
	loc := box.Location()
	if offer == nil {
		return nil
	}
	if offer.MaxSessions != nil {
		// A place on a waitlist counts too: its promotion later would take the member past the quota...
		from, until := offer.QuotaWindow(at.In(loc))
		n, err := model.Query[models.Booking]().
			Join("classes", "classes.id", "=", "bookings.class_id").
			WhereEq("bookings.user_id", userID).
			WhereIn("bookings.status", append(quotaStatuses(box), models.Waitlisted)).WhereRaw(sessionKept).
			WhereGe("classes.starts_at", from).WhereLt("classes.starts_at", until).
			WhereNe("bookings.id", except).
			Count(ctx)
		if err != nil {
			return err
		}
		if int64(n) >= *offer.MaxSessions {
			period := "cette semaine"
			if offer.QuotaPeriod == "month" {
				period = "ce mois-ci"
			}
			return refuse("Quota atteint : %d séance(s) sur %d %s avec la formule %s", n, *offer.MaxSessions, period, offer.Name)
		}
	}
	if offer.MaxFutureBookings != nil {
		n, err := model.Query[models.Booking]().
			Join("classes", "classes.id", "=", "bookings.class_id").
			WhereEq("bookings.user_id", userID).
			WhereIn("bookings.status", []models.BookingStatus{models.Booked, models.Waitlisted}).
			WhereGt("classes.starts_at", date.Now(ctx)).
			WhereNe("bookings.id", except).
			Count(ctx)
		if err != nil {
			return err
		}
		if int64(n) >= *offer.MaxFutureBookings {
			return refuse("Déjà %d réservation(s) à venir : la formule %s en permet %d à la fois", n, offer.Name, *offer.MaxFutureBookings)
		}
	}
	return nil
}

// quotaStatuses are the bookings that use up a session of the formula's quota. A late
// cancellation is only marked so when the member cancels themselves (the team chooses), and
// counts when the box charges late cancellations...
func quotaStatuses(box models.BoxSettings) []models.BookingStatus {
	if box.LateCancelUsesSession {
		return []models.BookingStatus{models.Booked, models.LateCancel}
	}
	return []models.BookingStatus{models.Booked}
}

// checkBookingWindow keeps self-service bookings between the box's opening of bookings and
// their closing before the class...
func checkBookingWindow(ctx context.Context, class models.Class, box models.BoxSettings) error {
	now := date.Now(ctx)
	if !class.StartsAt.After(now) {
		return refuse("Ce cours a déjà commencé")
	}
	if !class.StartsAt.Before(box.PlanningVisibleUntil(now)) {
		return refuse("Ce cours n'est pas encore publié")
	}
	if box.BookingClosesMinutes > 0 && class.StartsAt.Sub(now) < time.Duration(box.BookingClosesMinutes)*time.Minute {
		return refuse("Les réservations ferment %d min avant le cours", box.BookingClosesMinutes)
	}
	if box.BookingWindowDays > 0 {
		opens := date.Of(class.StartsAt.In(box.Location())).AddDays(-int(box.BookingWindowDays))
		if date.TodayIn(ctx, box.Location()).Before(opens) {
			return refuse("Les réservations de ce cours ouvrent le %s", FrenchDate(opens.In(box.Location())))
		}
	}
	return nil
}

func classVars(ctx context.Context, class models.Class, box models.BoxSettings) map[string]string {
	at := class.StartsAt.In(box.Location())
	name := class.Title
	if name == "" && class.ClassType != nil {
		name = class.ClassType.Name
	}
	return map[string]string{
		"cours": name,
		"date":  FrenchDate(at),
		"heure": at.Format("15h04"),
		"delai": strconv.FormatInt(box.CancellationHours, 10),
	}
}

var frenchDays = []string{"dimanche", "lundi", "mardi", "mercredi", "jeudi", "vendredi", "samedi"}
var frenchMonths = []string{"", "janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

func FrenchDate(t time.Time) string {
	return fmt.Sprintf("%s %d %s", frenchDays[t.Weekday()], t.Day(), frenchMonths[t.Month()])
}

// Membership is what a member's subscription allows around a given moment: the quota used in its
// week or month, the bookings ahead, and what the member may see of a class...
type Membership struct {
	Subscription  *models.Subscription `json:"subscription"`
	Used          int64                `json:"used"`
	Upcoming      int64                `json:"upcoming"`
	ShowWorkout   bool                 `json:"show_workout"`
	ShowAttendees bool                 `json:"show_attendees"`
	// NoShows are the member's absences that count over the box's window, and BannedUntil the end
	// of the suspension they brought, if any...
	NoShows          int64      `json:"no_shows"`
	NoShowWindowDays int64      `json:"no_show_window_days"`
	NoShowBanAfter   int64      `json:"no_show_ban_after"`
	BannedUntil      *time.Time `json:"banned_until"`
	// Suspension says why the member may not book, while a payment stays refused too long.
	Suspension string `json:"suspension"`
}

func MembershipAt(ctx context.Context, memberID int64, at time.Time) (Membership, error) {
	box, err := models.Box(ctx)
	if err != nil {
		return Membership{}, err
	}
	sub, err := subscriptionFor(ctx, memberID, date.Of(at.In(box.Location())))
	if err != nil {
		return Membership{}, err
	}
	// The member sees this subscription: the desk's notes on it stay with the team.
	if sub != nil {
		sub.Notes = ""
	}
	// Drop-ins and trials have no subscription: they see the session, not who comes...
	m := Membership{Subscription: sub, ShowWorkout: true, NoShowWindowDays: box.NoShowBanWindowDays, NoShowBanAfter: box.NoShowBanAfter}
	if m.NoShows, err = RecentNoShows(ctx, memberID); err != nil {
		return m, err
	}
	if m.BannedUntil, err = BannedUntil(ctx, memberID); err != nil {
		return m, err
	}
	upcoming, err := model.Query[models.Booking]().
		Join("classes", "classes.id", "=", "bookings.class_id").
		WhereEq("bookings.user_id", memberID).
		WhereIn("bookings.status", []models.BookingStatus{models.Booked, models.Waitlisted}).
		WhereGt("classes.starts_at", date.Now(ctx)).Count(ctx)
	if err != nil {
		return m, err
	}
	m.Upcoming = int64(upcoming)
	if refused, err := BookingSuspension(ctx, memberID); err != nil {
		return m, err
	} else if refused != nil {
		m.Suspension = SuspensionMessage(ctx, *refused, models.User{}, true)
	}
	if sub == nil || sub.Offer == nil {
		return m, nil
	}
	m.ShowWorkout, m.ShowAttendees = sub.Offer.ShowWorkout, sub.Offer.ShowAttendees
	from, until := sub.Offer.QuotaWindow(at.In(box.Location()))
	used, err := model.Query[models.Booking]().
		Join("classes", "classes.id", "=", "bookings.class_id").
		WhereEq("bookings.user_id", memberID).WhereIn("bookings.status", quotaStatuses(box)).WhereRaw(sessionKept).
		WhereGe("classes.starts_at", from).WhereLt("classes.starts_at", until).Count(ctx)
	m.Used = int64(used)
	return m, err
}
