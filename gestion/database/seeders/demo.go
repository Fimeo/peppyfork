package seeders

import (
	"context"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/actions"
	"app/features"
	"app/models"
)

func essentials(ctx context.Context) error {
	if err := actions.EnsureTemplates(ctx); err != nil {
		return err
	}
	if err := actions.EnsureExercises(ctx); err != nil {
		return err
	}
	if err := actions.EnsureWorkoutLibrary(ctx); err != nil {
		return err
	}
	count, err := model.Query[models.ReminderRule]().Count(ctx)
	if err != nil || count > 0 {
		return err
	}
	rules := []models.ReminderRule{
		{Name: "Absent depuis 14 jours", Kind: models.Inactive, Days: 14, CooldownDays: 21, TemplateKey: "reminder_inactive", Active: true},
		{Name: "Fréquence divisée par deux", Kind: models.FrequencyDrop, Days: 28, DropPercent: 50, CooldownDays: 30, TemplateKey: "reminder_frequency", Active: true},
		{Name: "Abonnement qui se termine", Kind: models.Expiring, Days: 7, CooldownDays: 14, TemplateKey: "subscription_expiring", Active: true},
		{Name: "Suivi 2 jours après l'essai", Kind: models.TrialFollowup, Days: 2, CooldownDays: 365, TemplateKey: "trial_followup", Active: true},
		{Name: "Anniversaire", Kind: models.BirthdayGreets, Days: 0, CooldownDays: 300, TemplateKey: "birthday", Active: false},
	}
	return model.CreateMany(ctx, rules)
}

var firstNames = []string{"Camille", "Léa", "Manon", "Chloé", "Emma", "Inès", "Sarah", "Julie", "Laura", "Marie", "Clara", "Lucie", "Anaïs", "Pauline", "Mathilde",
	"Lucas", "Hugo", "Thomas", "Nathan", "Louis", "Théo", "Maxime", "Antoine", "Julien", "Nicolas", "Romain", "Alexandre", "Quentin", "Paul", "Baptiste", "Kevin", "Yanis", "Mehdi", "Sofiane", "Karim"}
var lastNames = []string{"Martin", "Bernard", "Dubois", "Thomas", "Robert", "Richard", "Petit", "Durand", "Leroy", "Moreau", "Simon", "Laurent", "Lefebvre", "Michel", "Garcia",
	"David", "Bertrand", "Roux", "Vincent", "Fournier", "Morel", "Girard", "Andre", "Mercier", "Dupont", "Lambert", "Bonnet", "Francois", "Martinez", "Benali", "Nguyen", "Haddad"}

// demo fills a fictional box with a team, a planning, members, payments and a shop, so every
// screen has something to show...
func demo(ctx context.Context) error {
	if err := essentials(ctx); err != nil {
		return err
	}
	box, err := models.Box(ctx)
	if err != nil {
		return err
	}
	if err := features.EnableAll(ctx, &box); err != nil {
		return err
	}
	if n, err := model.Query[models.User]().Count(ctx); err != nil || n > 0 {
		return err
	}
	rng := rand.New(rand.NewPCG(42, 7))
	now := date.Now(ctx)
	paris, _ := time.LoadLocation("Europe/Paris")
	today := date.Today(ctx)

	if _, err := db.Table("box_settings").WhereEq("id", 1).Update(ctx, db.Values{
		"name":        "CrossFit Les Docks",
		"description": "Box de CrossFit de 400 m² au bord de l'eau. Cours encadrés du lundi au samedi, haltérophilie, gym et Hyrox. Tous niveaux bienvenus !",
		"address":     "12 quai des Docks", "zip": "69009", "city": "Lyon",
		"phone": "04 78 00 00 00", "email": "contact@lesdocks-crossfit.example", "website": "https://lesdocks-crossfit.example",
		"instagram": "@lesdocks.crossfit", "planning_visible_days": 14,
		"legal_name": "Les Docks Fitness SAS", "legal_form": "SAS au capital de 10 000 € · RCS Lyon 912 345 678",
		"siret": "91234567800014", "vat_number": "FR32912345678", "dunning_suspend_days": 14,
		"notifications": db.NewJSON(models.Notifications{BookingConfirmation: true, BookingCancelled: true, WaitlistPromoted: true,
			ClassCancelled: true, ClassMoved: true, SubscriptionExpiry: true, PaymentFailed: true, NewFeedPost: true, Welcome: true, LowStockAlert: true}),
	}); err != nil {
		return err
	}
	if err := models.ForgetBox(ctx); err != nil {
		return err
	}

	password, err := hash.Make(ctx, "demo1234")
	if err != nil {
		return err
	}
	staff := []models.User{
		{FirstName: "Alex", LastName: "Gérant", Email: "gerant@demo.fr", Role: models.Owner, HourlyRateCents: 0, Color: "#d8ff3e"},
		{FirstName: "Sophie", LastName: "Accueil", Email: "accueil@demo.fr", Role: models.Admin, HourlyRateCents: 1500, Color: "#9db4ff"},
		{FirstName: "Marco", LastName: "Rossi", Email: "coach@demo.fr", Role: models.Coach, HourlyRateCents: 2500, Color: "#ffb23e"},
		{FirstName: "Inès", LastName: "Benali", Email: "ines@demo.fr", Role: models.Coach, HourlyRateCents: 2500, Color: "#ff5d5d"},
		{FirstName: "Jordan", LastName: "Petit", Email: "jordan@demo.fr", Role: models.Coach, HourlyRateCents: 2200, Color: "#56d6a0"},
	}
	for i := range staff {
		staff[i].Password = password
		staff[i].Status = "active"
		staff[i].Phone = fmt.Sprintf("06 %02d %02d %02d %02d", rng.IntN(100), rng.IntN(100), rng.IntN(100), rng.IntN(100))
		staff[i].EmailVerifiedAt = &now
	}
	if err := model.CreateMany(ctx, staff); err != nil {
		return err
	}
	coaches := staff[2:]

	types := []models.ClassType{
		{Name: "CrossFit", OpenToTrials: true, Color: "#d8ff3e", DefaultCapacity: 14, DefaultDurationMin: 60, Description: "Le WOD du jour, tous niveaux, adapté par le coach."},
		{Name: "Haltérophilie", OpenToTrials: true, Color: "#9db4ff", DefaultCapacity: 10, DefaultDurationMin: 75, Description: "Arraché, épaulé-jeté : technique et force."},
		{Name: "Gymnastique", OpenToTrials: true, Color: "#ffb23e", DefaultCapacity: 12, DefaultDurationMin: 60, Description: "Tractions, muscle-up, handstand."},
		{Name: "Hyrox", OpenToTrials: true, Color: "#ff5d5d", DefaultCapacity: 16, DefaultDurationMin: 60, Description: "Endurance et préparation aux courses Hyrox."},
		{Name: "Open Box", Color: "#8e8e95", DefaultCapacity: 20, DefaultDurationMin: 90, Description: "Entraînement libre, sans coaching."},
	}
	if err := model.CreateMany(ctx, types); err != nil {
		return err
	}
	cf, halt, gym, hyrox, open := types[0], types[1], types[2], types[3], types[4]

	var templates []models.ScheduleTemplate
	add := func(t models.ClassType, days []int64, at string, coach int) {
		for _, d := range days {
			coachID := coaches[(coach+int(d))%len(coaches)].ID
			templates = append(templates, models.ScheduleTemplate{ClassTypeID: t.ID, Weekday: d, StartTime: at,
				DurationMin: t.DefaultDurationMin, Capacity: t.DefaultCapacity, CoachID: &coachID, Active: true})
		}
	}
	weekdays := []int64{1, 2, 3, 4, 5}
	add(cf, weekdays, "07:00", 0)
	add(cf, weekdays, "12:15", 1)
	add(cf, weekdays, "18:00", 2)
	add(cf, weekdays, "19:00", 0)
	add(cf, []int64{1, 3}, "20:00", 1)
	add(halt, []int64{2, 4}, "20:00", 2)
	add(gym, []int64{1, 5}, "20:00", 0)
	add(hyrox, []int64{3}, "12:15", 1)
	add(cf, []int64{6}, "10:00", 2)
	add(open, []int64{6}, "11:15", 0)
	add(hyrox, []int64{7}, "10:00", 1)
	if err := model.CreateMany(ctx, templates); err != nil {
		return err
	}

	// Six weeks of past classes and four ahead...
	start := date.Of(date.StartOfWeek(now.In(paris))).AddDays(-42)
	var classes []models.Class
	for day := start; day.Before(today.AddDays(28)); day = day.AddDays(1) {
		wd := int64(day.Weekday())
		if wd == 0 {
			wd = 7
		}
		for _, t := range templates {
			if t.Weekday != wd {
				continue
			}
			var h, m int
			fmt.Sscanf(t.StartTime, "%d:%d", &h, &m)
			d := day.In(paris)
			startsAt := time.Date(d.Year(), d.Month(), d.Day(), h, m, 0, 0, paris)
			classes = append(classes, models.Class{ClassTypeID: t.ClassTypeID, TemplateID: &t.ID, TemplateDay: &day, CoachID: t.CoachID,
				StartsAt: startsAt, EndsAt: startsAt.Add(time.Duration(t.DurationMin) * time.Minute), Capacity: t.Capacity})
		}
	}
	if err := model.CreateMany(ctx, classes); err != nil {
		return err
	}

	offers := []models.Offer{
		{Name: "Illimité", Kind: models.Membership, PriceCents: 9900, RegistrationFeeCents: 4900, CommitmentMonths: 12, Active: true, Position: 1,
			Description: "Accès à tous les cours, engagement 12 mois.", ShowWorkout: true, ShowAttendees: true},
		{Name: "Illimité sans engagement", Kind: models.Membership, PriceCents: 12000, RegistrationFeeCents: 4900, Active: true, SoldOnline: true, Position: 2,
			ShowWorkout: true, ShowAttendees: true},
		{Name: "3 séances / semaine", Kind: models.Membership, PriceCents: 8500, RegistrationFeeCents: 4900, CommitmentMonths: 6, MaxSessions: new(int64(3)), MaxFutureBookings: new(int64(3)), Active: true, Position: 3,
			ShowWorkout: true, ShowAttendees: true},
		{Name: "2 séances / semaine", Kind: models.Membership, PriceCents: 6900, RegistrationFeeCents: 4900, CommitmentMonths: 6, MaxSessions: new(int64(2)), MaxFutureBookings: new(int64(2)), Active: true, SoldOnline: true, Position: 4,
			ShowWorkout: true, ShowAttendees: true},
		{Name: "Carte 10 séances", Kind: models.Pack, PriceCents: 19000, SessionsCount: new(int64(10)), ValidityDays: new(int64(180)), Active: true, SoldOnline: true, Position: 5,
			MaxSessions: new(int64(8)), QuotaPeriod: "month", MaxFutureBookings: new(int64(2)), ShowWorkout: true},
		{Name: "Séance d'essai", Kind: models.Trial, PriceCents: 0, SessionsCount: new(int64(1)), ValidityDays: new(int64(14)), Active: true, Position: 6},
		{Name: "Drop-in", Kind: models.Dropin, PriceCents: 2000, SessionsCount: new(int64(1)), ValidityDays: new(int64(1)), Active: true, Position: 7},
	}
	if err := model.CreateMany(ctx, offers); err != nil {
		return err
	}
	// Promo codes: one for newcomers, one for the 10-session card, one used up and one expired...
	if err := model.CreateMany(ctx, []models.PromoCode{
		{Code: "BIENVENUE", Description: "Premier mois à -50 % pour les nouveaux", DiscountKind: models.DiscountPercent, DiscountValue: 50,
			OncePerMember: true, FirstSubscriptionOnly: true, OfferIDs: db.NewJSON([]int64{}), Active: true},
		{Code: "CARTE20", Description: "20 € de remise sur la carte 10 séances", DiscountKind: models.DiscountAmount, DiscountValue: 2000,
			OncePerMember: true, EndsOn: new(today.AddDays(60)), OfferIDs: db.NewJSON([]int64{offers[4].ID}), Active: true},
		{Code: "PORTESOUVERTES", Description: "Journée portes ouvertes", DiscountKind: models.DiscountPercent, DiscountValue: 30,
			MaxUses: new(int64(20)), OncePerMember: true, StartsOn: new(today.AddDays(-45)), EndsOn: new(today.AddDays(-30)),
			OfferIDs: db.NewJSON([]int64{}), Active: true},
	}); err != nil {
		return err
	}

	// Members, with subscriptions and the bookings of the past weeks...
	var members []models.User
	used := map[string]bool{}
	for len(members) < 64 {
		fn, ln := firstNames[rng.IntN(len(firstNames))], lastNames[rng.IntN(len(lastNames))]
		email := strings.ToLower(asciiOnly(fn) + "." + asciiOnly(ln) + "@exemple.fr")
		if used[email] {
			continue
		}
		used[email] = true
		joined := now.AddDate(0, -rng.IntN(20), -rng.IntN(28))
		birth := date.Of(time.Date(1975+rng.IntN(30), time.Month(1+rng.IntN(12)), 1+rng.IntN(28), 0, 0, 0, 0, time.UTC))
		cert := today.AddDays(rng.IntN(400) - 60)
		members = append(members, models.User{FirstName: fn, LastName: ln, Email: email, Role: models.Member, Status: "active",
			Phone:   fmt.Sprintf("06 %02d %02d %02d %02d", rng.IntN(100), rng.IntN(100), rng.IntN(100), rng.IntN(100)),
			Address: fmt.Sprintf("%d rue %s", 1+rng.IntN(120), []string{"de la République", "Garibaldi", "Paul Bert", "des Docks", "Victor Hugo"}[rng.IntN(5)]),
			Zip:     "6900" + fmt.Sprint(1+rng.IntN(9)), City: "Lyon", Birthdate: &birth, MedicalCertificateUntil: &cert,
			Source:    []string{"Instagram", "Bouche-à-oreille", "Google", "Passage devant la box", "Entreprise"}[rng.IntN(5)],
			CreatedAt: joined, UpdatedAt: joined})
	}
	// Everyone can sign in to the members' space with demo1234; adherent@demo.fr is the one to try...
	members[0].FirstName, members[0].LastName, members[0].Email = "Léa", "Martin", "adherent@demo.fr"
	for i := range members {
		members[i].Password = password
	}
	if err := model.CreateMany(ctx, members); err != nil {
		return err
	}

	type profile struct {
		sub    *models.Subscription
		weekly int // usual visits per week
		quit   int // days since they stopped coming (0 = still active)
	}
	profiles := make([]profile, len(members))
	var subs []models.Subscription
	for i, m := range members {
		var offer models.Offer
		switch r := rng.IntN(100); {
		case i == 0:
			offer = offers[2]
		case r < 45:
			offer = offers[0]
		case r < 55:
			offer = offers[1]
		case r < 72:
			offer = offers[2]
		case r < 85:
			offer = offers[3]
		case r < 95:
			offer = offers[4]
		default:
			offer = offers[5]
		}
		startDay := date.Of(m.CreatedAt)
		sub := models.Subscription{UserID: m.ID, OfferID: offer.ID, Status: models.Active, StartDate: startDay, PriceCents: offer.PriceCents,
			PaymentMethod: []string{"sepa", "sepa", "sepa", "online", "card", "transfer"}[rng.IntN(6)], SessionsLeft: offer.SessionsCount}
		if offer.CommitmentMonths > 0 {
			sub.CommitmentUntil = new(startDay.AddMonths(int(offer.CommitmentMonths)).AddDays(-1))
		}
		if offer.Kind == models.Membership {
			sub.RegistrationFee = offer.RegistrationFeeCents // charged with the first month below
		}
		if offer.ValidityDays != nil {
			startDay = today.AddDays(-rng.IntN(60))
			sub.StartDate = startDay
			sub.EndDate = new(startDay.AddDays(int(*offer.ValidityDays) - 1))
		}
		if offer.Kind == models.Trial {
			startDay = today.AddDays(-3)
			sub.StartDate, sub.EndDate = startDay, new(startDay.AddDays(13))
		}
		if i%11 == 3 {
			sub.EndDate = new(today.AddDays(3 + rng.IntN(10)))
		}
		if i%17 == 5 {
			sub.Status = models.PastDue
		}
		subs = append(subs, sub)
		weekly := map[string]int{"Illimité": 4, "Illimité sans engagement": 3, "3 séances / semaine": 3, "2 séances / semaine": 2}[offer.Name]
		if weekly == 0 {
			weekly = 1
		}
		profiles[i] = profile{weekly: weekly}
		if rng.IntN(100) < 15 {
			profiles[i].quit = 15 + rng.IntN(30)
		} else if rng.IntN(100) < 10 {
			profiles[i].quit = -1 // comes half as often lately
		}
	}
	if err := model.CreateMany(ctx, subs); err != nil {
		return err
	}
	for i := range subs {
		profiles[i].sub = &subs[i]
	}

	var bookings []models.Booking
	counts := map[int64]int64{}
	offerOf := map[int64]models.Offer{}
	for _, o := range offers {
		offerOf[o.ID] = o
	}
	for i, m := range members {
		p := profiles[i]
		offer := offerOf[p.sub.OfferID]
		perWindow := map[time.Time]int64{}
		ahead := int64(0)
		for _, c := range classes {
			if c.StartsAt.Before(m.CreatedAt) || date.Of(c.StartsAt).Before(p.sub.StartDate) {
				continue
			}
			past := c.StartsAt.Before(now)
			if !past && c.StartsAt.After(now.AddDate(0, 0, 7)) {
				continue
			}
			chance := p.weekly * 100 / 30
			if p.quit > 0 && c.StartsAt.After(now.AddDate(0, 0, -p.quit)) {
				continue
			}
			if p.quit == -1 && c.StartsAt.After(now.AddDate(0, 0, -28)) {
				chance /= 3
			}
			if c.ClassTypeID == open.ID {
				chance /= 2
			}
			if rng.IntN(100) >= chance || counts[c.ID] >= c.Capacity {
				continue
			}
			// Keep to the offer's rules, as the booking engine would (Léa keeps room to try it)...
			window, _ := offer.QuotaWindow(c.StartsAt.In(paris))
			if offer.MaxSessions != nil && perWindow[window] >= *offer.MaxSessions {
				continue
			}
			if !past && ((offer.MaxFutureBookings != nil && ahead >= *offer.MaxFutureBookings) || (i == 0 && ahead >= 1)) {
				continue
			}
			perWindow[window]++
			if !past {
				ahead++
			}
			counts[c.ID]++
			b := models.Booking{ClassID: c.ID, UserID: &m.ID, SubscriptionID: &p.sub.ID, Kind: "member", Status: models.Booked,
				CreatedAt: c.StartsAt.AddDate(0, 0, -2), UpdatedAt: c.StartsAt.AddDate(0, 0, -2)}
			if past {
				attendance := "present"
				if rng.IntN(100) < 6 {
					attendance = "absent"
				}
				b.Attendance = &attendance
			}
			if rng.IntN(100) < 4 {
				b.Status = models.Cancelled
				counts[c.ID]--
			}
			bookings = append(bookings, b)
		}
	}
	// A few drop-ins and trials, and a full class with a waitlist tomorrow...
	for i, c := range classes {
		if i%9 == 0 && counts[c.ID] < c.Capacity {
			kind := []string{"dropin", "trial"}[rng.IntN(2)]
			price := int64(2000)
			if kind == "trial" {
				price = 0
			}
			name := firstNames[rng.IntN(len(firstNames))] + " " + lastNames[rng.IntN(len(lastNames))]
			first, last, _ := strings.Cut(name, " ")
			guest := models.User{FirstName: first, LastName: last, Role: models.Member, Status: "active", Password: password,
				Email:  fmt.Sprintf("%s.%d@exemple.fr", strings.ToLower(asciiOnly(strings.ReplaceAll(name, " ", "."))), i),
				Phone:  fmt.Sprintf("06 %02d %02d %02d %02d", rng.IntN(100), rng.IntN(100), rng.IntN(100), rng.IntN(100)),
				Source: map[string]string{"dropin": "Drop-in", "trial": "Séance d'essai"}[kind]}
			if err := model.Create(ctx, &guest); err != nil {
				return err
			}
			bookings = append(bookings, models.Booking{ClassID: c.ID, UserID: &guest.ID, Kind: kind, GuestName: name,
				GuestEmail: guest.Email, GuestPhone: guest.Phone, Status: models.Booked,
				PriceCents: price, Paid: price > 0 && c.StartsAt.Before(now), CreatedAt: c.StartsAt.AddDate(0, 0, -1), UpdatedAt: c.StartsAt.AddDate(0, 0, -1)})
			counts[c.ID]++
		}
	}
	if err := model.CreateMany(ctx, bookings); err != nil {
		return err
	}
	for _, c := range classes {
		if c.StartsAt.After(now.Add(20*time.Hour)) && c.StartsAt.Before(now.Add(44*time.Hour)) && c.ClassTypeID == cf.ID && c.StartsAt.In(paris).Hour() == 18 {
			if err := fillWithWaitlist(ctx, c, members, rng); err != nil {
				return err
			}
			break
		}
	}

	// Payments: each membership month, packs once, a few failures...
	var payments []models.Payment
	for i, s := range subs {
		offer := offers[0]
		for _, o := range offers {
			if o.ID == s.OfferID {
				offer = o
			}
		}
		uid, sid := s.UserID, s.ID
		if offer.Kind != models.Membership {
			if offer.PriceCents > 0 {
				paid := s.StartDate.In(paris)
				payments = append(payments, models.Payment{UserID: &uid, SubscriptionID: &sid, Label: offer.Name, AmountCents: offer.PriceCents,
					Status: "paid", Method: "card", PaidAt: &paid, DueDate: &s.StartDate, CreatedAt: paid, UpdatedAt: paid})
			}
			continue
		}
		for due := s.StartDate; !due.After(today); due = due.AddMonths(1) {
			d := due
			at := due.In(paris).Add(9 * time.Hour)
			p := models.Payment{UserID: &uid, SubscriptionID: &sid, Label: fmt.Sprintf("%s · %s", offer.Name, monthLabel(at)),
				AmountCents: s.PriceCents, Status: "paid", Method: s.PaymentMethod, DueDate: &d, PaidAt: &at, CreatedAt: at, UpdatedAt: at}
			if d == s.StartDate {
				p.AmountCents += offer.RegistrationFeeCents
				p.Label += " + frais d'inscription"
			}
			if due.AddMonths(1).After(today) && (s.Status == models.PastDue) {
				p.Status, p.PaidAt, p.FailureReason = "failed", nil, "Prélèvement SEPA rejeté (provision insuffisante)"
				p.FailedAt = &at
			} else if due.AddMonths(1).After(today) && i%7 == 2 && s.PaymentMethod == "transfer" {
				p.Status, p.PaidAt = "pending", nil
			}
			payments = append(payments, p)
		}
	}
	if err := model.CreateMany(ctx, payments); err != nil {
		return err
	}

	products := []models.Product{
		{Name: "Shaker Les Docks", Category: "Accessoires", SKU: "ACC-SHK", PriceCents: 1200, CostCents: 450, Stock: 18, LowStockThreshold: 5, Active: true, TrackStock: true},
		{Name: "T-shirt Les Docks", Category: "Textile", SKU: "TXT-TS", PriceCents: 2500, CostCents: 900, Stock: 24, LowStockThreshold: 6, Active: true, TrackStock: true},
		{Name: "Sweat Les Docks", Category: "Textile", SKU: "TXT-SW", PriceCents: 4900, CostCents: 2200, Stock: 7, LowStockThreshold: 3, Active: true, TrackStock: true},
		{Name: "Whey 1 kg chocolat", Category: "Nutrition", SKU: "NUT-WHEY", PriceCents: 3500, CostCents: 2000, Stock: 2, LowStockThreshold: 3, Active: true, TrackStock: true},
		{Name: "Barre protéinée", Category: "Nutrition", SKU: "NUT-BAR", PriceCents: 300, CostCents: 120, Stock: 48, LowStockThreshold: 12, Active: true, TrackStock: true},
		{Name: "Boisson isotonique", Category: "Nutrition", SKU: "NUT-ISO", PriceCents: 250, CostCents: 90, Stock: 30, LowStockThreshold: 10, Active: true, TrackStock: true},
		{Name: "Magnésie 250 g", Category: "Accessoires", SKU: "ACC-MAG", PriceCents: 900, CostCents: 350, Stock: 9, LowStockThreshold: 4, Active: true, TrackStock: true},
		{Name: "Genouillères 7 mm", Category: "Équipement", SKU: "EQP-GEN", PriceCents: 5500, CostCents: 2800, Stock: 4, LowStockThreshold: 2, Active: true, TrackStock: true},
		{Name: "Corde à sauter speed", Category: "Équipement", SKU: "EQP-JR", PriceCents: 2900, CostCents: 1100, Stock: 1, LowStockThreshold: 2, Active: true, TrackStock: true},
		{Name: "Maniques (grips)", Category: "Équipement", SKU: "EQP-GRP", PriceCents: 3900, CostCents: 1600, Stock: 6, LowStockThreshold: 2, Active: true, TrackStock: true},
		{Name: "Café", Category: "Bar", SKU: "BAR-CAF", PriceCents: 150, CostCents: 30, Active: true},
	}
	if err := model.CreateMany(ctx, products); err != nil {
		return err
	}
	var movements []models.StockMovement
	for _, p := range products {
		if !p.TrackStock {
			continue
		}
		at := now.AddDate(0, -2, 0)
		movements = append(movements, models.StockMovement{ProductID: p.ID, Delta: p.Stock + 10, Reason: "purchase", Note: "Stock initial", AuthorID: &staff[0].ID, CreatedAt: at, UpdatedAt: at})
	}
	if err := model.CreateMany(ctx, movements); err != nil {
		return err
	}
	for i := 0; i < 26; i++ {
		p := products[rng.IntN(len(products))]
		m := members[rng.IntN(len(members))]
		at := now.AddDate(0, 0, -rng.IntN(45)).Add(-time.Duration(rng.IntN(10)) * time.Hour)
		qty := int64(1 + rng.IntN(2))
		sale := models.Sale{UserID: &m.ID, CustomerName: m.Name(), TotalCents: p.PriceCents * qty, PaymentMethod: []string{"card", "cash", "card"}[rng.IntN(3)],
			Status: "paid", SellerID: &staff[1].ID, CreatedAt: at, UpdatedAt: at}
		if err := model.Create(ctx, &sale); err != nil {
			return err
		}
		if err := model.CreateMany(ctx, []models.SaleItem{{SaleID: sale.ID, ProductID: p.ID, Name: p.Name, Quantity: qty, UnitPriceCents: p.PriceCents}}); err != nil {
			return err
		}
		if p.TrackStock {
			if err := model.Create(ctx, &models.StockMovement{ProductID: p.ID, Delta: -qty, Reason: "sale", SaleID: &sale.ID, AuthorID: &staff[1].ID, CreatedAt: at, UpdatedAt: at}); err != nil {
				return err
			}
		}
		if err := model.Create(ctx, &models.Payment{UserID: &m.ID, SaleID: &sale.ID, Label: fmt.Sprintf("Boutique n°%d · %d× %s", sale.ID, qty, p.Name), AmountCents: sale.TotalCents,
			Status: "paid", Method: sale.PaymentMethod, PaidAt: &at, CreatedAt: at, UpdatedAt: at}); err != nil {
			return err
		}
	}

	// The theme members see before the detail, a body part a day...
	demoFocus := []string{"Jambes / tirage", "Gym & engine", "Haut du corps", "Haltéro", "Cardio long", "Partner WOD"}
	// Two weeks of programming: this week for everyone, next week ready for the coaches...
	monday := date.Of(date.StartOfWeek(now.In(paris)))
	for i, w := range demoWorkouts {
		day := monday.AddDays(i + i/6) // Monday to Saturday, twice
		ct := cf.ID
		workout := models.Workout{Date: day, ClassTypeID: &ct, Title: w.title, Focus: demoFocus[i%len(demoFocus)], Visibility: workoutVisibility(day, today), AuthorID: &coaches[i%3].ID,
			Blocks: db.NewJSON(w.blocks), CoachNotes: w.notes, ScoreType: scoreTypeOf(w.blocks)}
		if err := model.Create(ctx, &workout); err != nil {
			return err
		}
		if workout.ScoreType != nil && day.Before(today) {
			if err := demoWodScores(ctx, workout, members[:24], rng); err != nil {
				return err
			}
		}
	}
	// Hyrox has its own programming, and the Monday 20:00 CrossFit class prepares the Open apart...
	for _, day := range []date.Date{monday.AddDays(2), monday.AddDays(6)} {
		ht := hyrox.ID
		w := models.Workout{Date: day, ClassTypeID: &ht, Title: "Hyrox simulation", Visibility: workoutVisibility(day, today),
			AuthorID: &coaches[1].ID, Blocks: db.NewJSON(hyroxBlocks), ScoreType: scoreTypeOf(hyroxBlocks)}
		if err := model.Create(ctx, &w); err != nil {
			return err
		}
	}
	for _, c := range classes {
		at := c.StartsAt.In(paris)
		if c.ClassTypeID != cf.ID || date.Of(at) != monday || at.Hour() != 20 {
			continue
		}
		ct := cf.ID
		w := models.Workout{Date: monday, ClassTypeID: &ct, ClassID: &c.ID, Title: "Prépa Open", Visibility: workoutVisibility(monday, today),
			AuthorID: &coaches[0].ID, Blocks: db.NewJSON(openPrepBlocks), CoachNotes: "Groupe compétiteurs : standards Open, juges en binôme.",
			ScoreType: scoreTypeOf(openPrepBlocks)}
		if err := model.Create(ctx, &w); err != nil {
			return err
		}
		if w.ScoreType != nil && monday.Before(today) {
			if err := demoWodScores(ctx, w, members[:24], rng); err != nil {
				return err
			}
		}
	}
	if err := demoPerformances(ctx, members[:24], coaches[0], today, rng); err != nil {
		return err
	}

	posts := []models.FeedPost{
		{Title: "Fermeture exceptionnelle le 25 décembre", Body: "La box sera fermée le 25 décembre et le 1er janvier. Bonnes fêtes à tous ! Le planning des vacances est en ligne.", Pinned: true, Published: true, AuthorID: &staff[0].ID},
		{Title: "Compétition interne le 18 janvier", Body: "Inscriptions ouvertes à l'accueil : 3 WODs en équipe de deux, toutes catégories. Ambiance garantie !", Published: true, AuthorID: &staff[0].ID},
		{Title: "Nouveau créneau Hyrox le dimanche", Body: "À partir de ce mois-ci, Inès vous attend le dimanche à 10h pour une séance Hyrox.", Published: true, AuthorID: &coaches[1].ID},
	}
	if err := model.CreateMany(ctx, posts); err != nil {
		return err
	}

	var entries []models.CoachTimeEntry
	for i, c := range coaches {
		for w := 0; w < 4; w++ {
			entries = append(entries, models.CoachTimeEntry{CoachID: c.ID, Date: today.AddDays(-7*w - i), Minutes: int64(60 + 30*rng.IntN(4)),
				Kind: []string{"admin", "cleaning", "event", "training"}[rng.IntN(4)], Note: "", AuthorID: &staff[0].ID})
		}
	}
	if err := model.CreateMany(ctx, entries); err != nil {
		return err
	}
	if err := demoProspects(ctx, staff[1], staff[0], today, now); err != nil {
		return err
	}
	if err := followup(ctx); err != nil {
		return err
	}
	if err := journeys(ctx); err != nil {
		return err
	}
	// Invoices come once the whole history is there, numbered in the order it was paid...
	if _, err := actions.BackfillInvoices(ctx); err != nil {
		return err
	}
	return media(ctx)
}

func fillWithWaitlist(ctx context.Context, c models.Class, members []models.User, rng *rand.Rand) error {
	booked, err := model.Query[models.Booking]().WhereEq("class_id", c.ID).WhereEq("status", models.Booked).Pluck[*int64](ctx, "user_id")
	if err != nil {
		return err
	}
	taken := map[int64]bool{}
	for _, id := range booked {
		if id != nil {
			taken[*id] = true
		}
	}
	n := int64(len(booked))
	position := int64(1)
	for _, m := range members[rng.IntN(10):] {
		if taken[m.ID] {
			continue
		}
		b := models.Booking{ClassID: c.ID, UserID: &m.ID, Kind: "member", Status: models.Booked}
		if n >= c.Capacity {
			b.Status, b.WaitlistPosition = models.Waitlisted, new(position)
			position++
		}
		if err := model.Create(ctx, &b); err != nil {
			return err
		}
		n++
		if position > 3 {
			return nil
		}
	}
	return nil
}

func monthLabel(t time.Time) string {
	months := []string{"", "janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}
	return fmt.Sprintf("%s %d", months[t.Month()], t.Year())
}

func asciiOnly(s string) string {
	r := strings.NewReplacer("é", "e", "è", "e", "ë", "e", "ï", "i", "î", "i", "ç", "c", "à", "a", "É", "E")
	return r.Replace(s)
}

// workoutVisibility shows the members what is already past or due tomorrow, keeps the rest for
// the coaches, and leaves the last days as drafts...
func workoutVisibility(day, today date.Date) models.WorkoutVisibility {
	switch {
	case day.Before(today.AddDays(2)):
		return models.WorkoutMembers
	case day.Before(today.AddDays(9)):
		return models.WorkoutCoaches
	}
	return models.WorkoutDraft
}

func minutes(n int64) *int64 { return &n }

type demoWorkout struct {
	title  string
	blocks []models.WorkoutBlock
	notes  string
}

var hyroxBlocks = []models.WorkoutBlock{
	{Title: "Échauffement", Kind: "warmup", Content: "1 km run facile\nMobilité hanches"},
	{Title: "WOD", Kind: "metcon", Format: "for_time", TimeCapMin: minutes(45), Content: "4 tours :\n1 km run\n250 m SkiErg\n25 m sled push\n20 wall balls 6/4 kg"},
}

var openPrepBlocks = []models.WorkoutBlock{
	{Title: "Skill", Kind: "skill", Format: "emom", TimeCapMin: minutes(10), Content: "Min 1 : 3 bar muscle-ups\nMin 2 : 30 double unders"},
	{Title: "WOD", Kind: "metcon", Format: "amrap", TimeCapMin: minutes(12), Content: "12 dumbbell snatches 22,5/15 kg\n9 chest-to-bar\n6 burpees box jump over"},
}

var demoWorkouts = []demoWorkout{
	{"Fran revisité", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Content: "3 tours :\n10 air squats\n10 PVC pass-through\n200 m row"},
		{Title: "Force", Kind: "strength", Format: "sets", Content: "Front squat 5×3 @ 80 %\nRepos 2 min"},
		{Title: "WOD", Kind: "metcon", Format: "for_time", TimeCapMin: minutes(10), Content: "21-15-9\nThrusters 43/30 kg\nTractions"},
	}, "Scaling : thrusters 30/20 kg, tractions élastique ou ring rows."},
	{"Engine day", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Format: "emom", TimeCapMin: minutes(10), Content: "Min 1 : 12/10 cal bike\nMin 2 : 8 burpees"},
		{Title: "Skill", Kind: "skill", Content: "Toes-to-bar : kipping, 5 × 5 reps propres"},
		{Title: "WOD", Kind: "metcon", Format: "amrap", TimeCapMin: minutes(20), Content: "400 m run\n15 wall balls 9/6 kg\n10 toes-to-bar"},
	}, "Objectif 5 tours et plus. Knee raises pour les débutants."},
	{"Barbell cycling", []models.WorkoutBlock{
		{Title: "Mobilité", Kind: "warmup", Content: "Hanches / épaules 8 min"},
		{Title: "Haltéro", Kind: "strength", Format: "emom", TimeCapMin: minutes(12), Content: "1 power clean toutes les 45 s\nMonter en charge"},
		{Title: "WOD", Kind: "metcon", Format: "for_time", TimeCapMin: minutes(8), Content: "30 clean & jerk 60/40 kg"},
	}, "Charge qui permet des séries de 5 sans casser."},
	{"Partner WOD", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Content: "Jeu de relais par équipes"},
		{Title: "Force", Kind: "strength", Format: "sets", Content: "Deadlift 4×6"},
		{Title: "WOD", Kind: "metcon", Format: "rounds", TimeCapMin: minutes(25), Content: "En binôme, 3 tours :\n50 cal row\n40 KB swings\n30 box jumps\n20 burpees"},
	}, "Un seul partenaire travaille à la fois."},
	{"Hero WOD", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Content: "2 tours : 400 m run, 10 inchworms"},
		{Title: "WOD", Kind: "metcon", Format: "for_time", TimeCapMin: minutes(50), Content: "1 mile run\n100 tractions\n200 pompes\n300 squats\n1 mile run\n(partition libre)"},
	}, "Demi-Murph pour ceux qui reprennent."},
	{"Saturday sweat", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Content: "Échauffement collectif 10 min"},
		{Title: "WOD", Kind: "metcon", Format: "amrap", TimeCapMin: minutes(30), Content: "En équipe de 3 :\n100 double unders\n50 KB swings\n25 burpees"},
	}, ""},
	{"Back squat day", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Content: "Mobilité chevilles + 2 tours goblet squats"},
		{Title: "Force", Kind: "strength", Format: "sets", Content: "Back squat 5-5-3-3-1-1\nMonter jusqu'à une lourde du jour"},
		{Title: "WOD", Kind: "metcon", Format: "for_time", TimeCapMin: minutes(12), Content: "5 tours :\n10 back squats 60/40 kg\n10 burpees over the bar"},
	}, ""},
	{"Gymnastique", []models.WorkoutBlock{
		{Title: "Skill", Kind: "skill", Format: "emom", TimeCapMin: minutes(12), Content: "Min 1 : 3-5 strict pull-ups\nMin 2 : 20 s hollow hold\nMin 3 : 5 HSPU (ou pike push-ups)"},
		{Title: "WOD", Kind: "metcon", Format: "tabata", TimeCapMin: minutes(16), Content: "4 tabatas :\nAir squats\nPompes\nSit-ups\nRow (cal)"},
	}, ""},
	{"Long chipper", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Content: "10 min de row léger + mobilité"},
		{Title: "WOD", Kind: "metcon", Format: "chipper", TimeCapMin: minutes(30), Content: "50 wall balls\n40 cal row\n30 KB swings\n20 box jumps\n10 thrusters 43/30 kg"},
	}, ""},
	{"Intervalles", []models.WorkoutBlock{
		{Title: "Échauffement", Kind: "warmup", Content: "3 tours : 200 m run, 10 lunges"},
		{Title: "WOD", Kind: "metcon", Format: "intervals", TimeCapMin: minutes(24), Content: "6 × (3 min de travail / 1 min de repos) :\n300 m run\nMax burpees dans le temps restant"},
	}, ""},
	{"Oly day", []models.WorkoutBlock{
		{Title: "Skill", Kind: "skill", Content: "Snatch balance 5×3"},
		{Title: "Haltéro", Kind: "strength", Format: "sets", Content: "Power snatch : 1 RM du jour en 15 min"},
		{Title: "Accessoires", Kind: "accessory", Content: "3 × 12 strict press haltères\n3 × 20 s L-sit"},
	}, ""},
	{"Team Saturday", []models.WorkoutBlock{
		{Title: "WOD", Kind: "metcon", Format: "amrap", TimeCapMin: minutes(35), Content: "En équipe de 4, relais :\n500 m row\n30 thrusters 30/20 kg\n20 bar-facing burpees"},
	}, ""},
}
