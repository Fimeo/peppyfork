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
	"app/models"
)

func essentials(ctx context.Context) error {
	if err := actions.EnsureTemplates(ctx); err != nil {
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
		"instagram": "@lesdocks.crossfit",
		"notifications": db.NewJSON(models.Notifications{BookingConfirmation: true, BookingCancelled: true, WaitlistPromoted: true,
			ClassCancelled: true, SubscriptionExpiry: true, PaymentFailed: true, NewFeedPost: true, Welcome: true, LowStockAlert: true}),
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
		{Name: "CrossFit", Color: "#d8ff3e", DefaultCapacity: 14, DefaultDurationMin: 60, Description: "Le WOD du jour, tous niveaux, adapté par le coach."},
		{Name: "Haltérophilie", Color: "#9db4ff", DefaultCapacity: 10, DefaultDurationMin: 75, Description: "Arraché, épaulé-jeté : technique et force."},
		{Name: "Gymnastique", Color: "#ffb23e", DefaultCapacity: 12, DefaultDurationMin: 60, Description: "Tractions, muscle-up, handstand."},
		{Name: "Hyrox", Color: "#ff5d5d", DefaultCapacity: 16, DefaultDurationMin: 60, Description: "Endurance et préparation aux courses Hyrox."},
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
			classes = append(classes, models.Class{ClassTypeID: t.ClassTypeID, TemplateID: &t.ID, CoachID: t.CoachID,
				StartsAt: startsAt, EndsAt: startsAt.Add(time.Duration(t.DurationMin) * time.Minute), Capacity: t.Capacity})
		}
	}
	if err := model.CreateMany(ctx, classes); err != nil {
		return err
	}

	offers := []models.Offer{
		{Name: "Illimité", Kind: models.Membership, PriceCents: 9900, RegistrationFeeCents: 4900, CommitmentMonths: 12, Active: true, Position: 1,
			Description: "Accès à tous les cours, engagement 12 mois."},
		{Name: "Illimité sans engagement", Kind: models.Membership, PriceCents: 12000, RegistrationFeeCents: 4900, Active: true, Position: 2},
		{Name: "3 séances / semaine", Kind: models.Membership, PriceCents: 8500, RegistrationFeeCents: 4900, CommitmentMonths: 6, SessionsPerWeek: new(int64(3)), Active: true, Position: 3},
		{Name: "2 séances / semaine", Kind: models.Membership, PriceCents: 6900, RegistrationFeeCents: 4900, CommitmentMonths: 6, SessionsPerWeek: new(int64(2)), Active: true, Position: 4},
		{Name: "Carte 10 séances", Kind: models.Pack, PriceCents: 19000, SessionsCount: new(int64(10)), ValidityDays: new(int64(180)), Active: true, Position: 5},
		{Name: "Séance d'essai", Kind: models.Trial, PriceCents: 0, SessionsCount: new(int64(1)), ValidityDays: new(int64(14)), Active: true, Position: 6},
		{Name: "Drop-in", Kind: models.Dropin, PriceCents: 2000, SessionsCount: new(int64(1)), ValidityDays: new(int64(1)), Active: true, Position: 7},
	}
	if err := model.CreateMany(ctx, offers); err != nil {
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
			PaymentMethod: []string{"sepa", "sepa", "sepa", "stripe", "card", "transfer"}[rng.IntN(6)], SessionsLeft: offer.SessionsCount}
		if offer.CommitmentMonths > 0 {
			sub.CommitmentUntil = new(startDay.AddMonths(int(offer.CommitmentMonths)).AddDays(-1))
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
	for i, m := range members {
		p := profiles[i]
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
			bookings = append(bookings, models.Booking{ClassID: c.ID, Kind: kind, GuestName: name,
				GuestEmail: strings.ToLower(asciiOnly(strings.ReplaceAll(name, " ", ".")) + "@exemple.fr"), Status: models.Booked,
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
		{Name: "Shaker Les Docks", Category: "Accessoires", SKU: "ACC-SHK", PriceCents: 1200, CostCents: 450, Stock: 18, LowStockThreshold: 5, Active: true},
		{Name: "T-shirt Les Docks", Category: "Textile", SKU: "TXT-TS", PriceCents: 2500, CostCents: 900, Stock: 24, LowStockThreshold: 6, Active: true},
		{Name: "Sweat Les Docks", Category: "Textile", SKU: "TXT-SW", PriceCents: 4900, CostCents: 2200, Stock: 7, LowStockThreshold: 3, Active: true},
		{Name: "Whey 1 kg chocolat", Category: "Nutrition", SKU: "NUT-WHEY", PriceCents: 3500, CostCents: 2000, Stock: 2, LowStockThreshold: 3, Active: true},
		{Name: "Barre protéinée", Category: "Nutrition", SKU: "NUT-BAR", PriceCents: 300, CostCents: 120, Stock: 48, LowStockThreshold: 12, Active: true},
		{Name: "Boisson isotonique", Category: "Nutrition", SKU: "NUT-ISO", PriceCents: 250, CostCents: 90, Stock: 30, LowStockThreshold: 10, Active: true},
		{Name: "Magnésie 250 g", Category: "Accessoires", SKU: "ACC-MAG", PriceCents: 900, CostCents: 350, Stock: 9, LowStockThreshold: 4, Active: true},
		{Name: "Genouillères 7 mm", Category: "Équipement", SKU: "EQP-GEN", PriceCents: 5500, CostCents: 2800, Stock: 4, LowStockThreshold: 2, Active: true},
		{Name: "Corde à sauter speed", Category: "Équipement", SKU: "EQP-JR", PriceCents: 2900, CostCents: 1100, Stock: 1, LowStockThreshold: 2, Active: true},
		{Name: "Maniques (grips)", Category: "Équipement", SKU: "EQP-GRP", PriceCents: 3900, CostCents: 1600, Stock: 6, LowStockThreshold: 2, Active: true},
	}
	if err := model.CreateMany(ctx, products); err != nil {
		return err
	}
	var movements []models.StockMovement
	for _, p := range products {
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
		if err := model.Create(ctx, &models.StockMovement{ProductID: p.ID, Delta: -qty, Reason: "sale", SaleID: &sale.ID, AuthorID: &staff[1].ID, CreatedAt: at, UpdatedAt: at}); err != nil {
			return err
		}
		if err := model.Create(ctx, &models.Payment{UserID: &m.ID, SaleID: &sale.ID, Label: "Boutique · " + p.Name, AmountCents: sale.TotalCents,
			Status: "paid", Method: sale.PaymentMethod, PaidAt: &at, CreatedAt: at, UpdatedAt: at}); err != nil {
			return err
		}
	}

	// This week's programming...
	monday := date.Of(date.StartOfWeek(now.In(paris)))
	wods := []struct{ title, warmup, strength, metcon string }{
		{"Fran revisité", "3 tours : 10 air squats, 10 PVC pass-through, 200 m row", "Front squat 5×3 @ 80 %", "21-15-9 : thrusters 43/30 kg, tractions\nCap 10 min"},
		{"Engine day", "10 min EMOM : 12/10 cal bike + 8 burpees", "Strict press 5×5", "AMRAP 20 : 400 m run, 15 wall balls, 10 toes-to-bar"},
		{"Barbell cycling", "Mobilité hanches / épaules 8 min", "Power clean : 1 rep toutes les 45 s pendant 12 min", "For time : 30 clean & jerk 60/40 kg\nCap 8 min"},
		{"Partner WOD", "Jeu de relais par équipes", "Deadlift 4×6", "En binôme, 3 tours : 50 cal row, 40 KB swings, 30 box jumps, 20 burpees"},
		{"Hero WOD", "2 tours : 400 m run, 10 inchworms", "Bench press 5×5", "For time : 1 mile run, 100 tractions, 200 pompes, 300 squats, 1 mile run (partition libre)"},
		{"Saturday sweat", "Échauffement collectif 10 min", "Back squat 3×8", "En équipe de 3 : AMRAP 30 de 100 du, 50 KB swings, 25 burpees"},
	}
	for i, w := range wods {
		ct := cf.ID
		workout := models.Workout{Date: monday.AddDays(i), ClassTypeID: &ct, Title: w.title, Published: monday.AddDays(i).Before(today.AddDays(2)), AuthorID: &coaches[i%3].ID,
			Blocks:     db.NewJSON([]models.WorkoutBlock{{Title: "Échauffement", Kind: "warmup", Content: w.warmup}, {Title: "Force", Kind: "strength", Content: w.strength}, {Title: "WOD", Kind: "metcon", Content: w.metcon}}),
			CoachNotes: "Scaling : réduire la charge de 30 % et adapter les tractions (bandes ou ring rows)."}
		if err := model.Create(ctx, &workout); err != nil {
			return err
		}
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
	return model.CreateMany(ctx, entries)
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
