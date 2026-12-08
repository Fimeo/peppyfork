package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/actions"
	"app/database/factories"
	"app/models"
)

func on(s string) date.Date {
	d, err := date.Parse(s)
	if err != nil {
		panic(err)
	}
	return d
}

func parisAt(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", s, paris())
	if err != nil {
		panic(err)
	}
	return t
}

func statsOffer(t *testing.T, client *laraveltest.Client, kind models.OfferKind, price, fee int64) models.Offer {
	t.Helper()
	offer := models.Offer{Name: string(kind), Kind: kind, PriceCents: price, RegistrationFeeCents: fee, Active: true}
	if err := model.Create(client.Context(), &offer); err != nil {
		t.Fatal(err)
	}
	return offer
}

// statsSub gives member a subscription from start to end ("" for none).
func statsSub(t *testing.T, client *laraveltest.Client, member models.User, offer models.Offer, start, end string,
	mods ...func(*models.Subscription)) models.Subscription {
	t.Helper()
	sub := models.Subscription{UserID: member.ID, OfferID: offer.ID, Status: models.Active, StartDate: on(start),
		PriceCents: offer.PriceCents, PaymentMethod: "sepa", BillingAnchor: models.AnchorAnniversary}
	if end != "" {
		sub.EndDate = new(on(end))
	}
	for _, mod := range mods {
		mod(&sub)
	}
	if err := model.Create(client.Context(), &sub); err != nil {
		t.Fatal(err)
	}
	return sub
}

func statsPayment(t *testing.T, client *laraveltest.Client, p models.Payment) {
	t.Helper()
	if p.Status == "" {
		p.Status = "paid"
	}
	if err := model.Create(client.Context(), &p); err != nil {
		t.Fatal(err)
	}
}

func TestRevenueSplitsEachMonthByWhatWasPaidFor(t *testing.T) {
	client, _ := newBox(t)
	ctx := client.Context()
	member := client.Create(factories.User)
	membership := statsOffer(t, client, models.Membership, 9900, 4900)
	dropin := statsOffer(t, client, models.Dropin, 2000, 0)
	sub := statsSub(t, client, member, membership, "2026-03-05", "", func(s *models.Subscription) { s.RegistrationFee = 4900 })
	visit := statsSub(t, client, member, dropin, "2026-03-10", "2026-03-10")
	sale := models.Sale{TotalCents: 2500, Status: "paid", PaymentMethod: "card"}
	if err := model.Create(ctx, &sale); err != nil {
		t.Fatal(err)
	}

	statsPayment(t, client, models.Payment{SubscriptionID: &sub.ID, AmountCents: 14800, PaidAt: new(parisAt("2026-03-05 09:00"))})
	statsPayment(t, client, models.Payment{SubscriptionID: &sub.ID, AmountCents: 9900, PaidAt: new(parisAt("2026-04-01 00:30"))})
	statsPayment(t, client, models.Payment{SubscriptionID: &sub.ID, AmountCents: 9900, Status: "pending"})
	statsPayment(t, client, models.Payment{SubscriptionID: &visit.ID, AmountCents: 2000, PaidAt: new(parisAt("2026-03-10 18:00"))})
	statsPayment(t, client, models.Payment{SaleID: &sale.ID, AmountCents: 2500, PaidAt: new(parisAt("2026-03-31 23:30"))})
	statsPayment(t, client, models.Payment{Label: "Location de salle", AmountCents: 1000, PaidAt: new(parisAt("2026-03-20 10:00"))})
	statsPayment(t, client, models.Payment{SaleID: &sale.ID, AmountCents: 700, Status: "refunded", PaidAt: new(parisAt("2026-03-21 10:00"))})

	months, err := actions.Revenue(ctx, actions.Period{From: on("2026-03-01"), Until: on("2026-05-01")})
	if err != nil {
		t.Fatal(err)
	}
	want := []actions.RevenueMonth{
		{Month: "2026-03", Formulas: 9900, Fees: 4900, Dropins: 2000, Shop: 2500, Other: 1000, Total: 20300},
		{Month: "2026-04", Formulas: 9900, Total: 9900},
	}
	if len(months) != 2 || months[0] != want[0] || months[1] != want[1] {
		t.Errorf("revenue = %+v, want %+v", months, want)
	}
}

func TestMRRCountsTheRunningMembershipsAtTheirMonthlyPrice(t *testing.T) {
	client, _ := newBox(t)
	membership := statsOffer(t, client, models.Membership, 9900, 0)
	pack := statsOffer(t, client, models.Pack, 19000, 0)
	statsSub(t, client, client.Create(factories.User), membership, "2026-01-01", "")
	statsSub(t, client, client.Create(factories.User), membership, "2026-01-01", "", func(s *models.Subscription) {
		s.PriceCents = 5000
		s.PausedFrom, s.PausedUntil = new(on("2026-03-10")), new(on("2026-03-20"))
	})
	statsSub(t, client, client.Create(factories.User), membership, "2026-01-01", "", func(s *models.Subscription) { s.Status = models.Pending })
	statsSub(t, client, client.Create(factories.User), membership, "2026-01-01", "2026-02-28", func(s *models.Subscription) { s.Status = models.Ended })
	statsSub(t, client, client.Create(factories.User), membership, "2026-04-01", "")
	statsSub(t, client, client.Create(factories.User), pack, "2026-03-01", "2026-08-31")

	points, err := actions.MRR(client.Context(), []date.Date{on("2026-03-15"), on("2026-03-25")})
	if err != nil {
		t.Fatal(err)
	}
	if points[0].MRR != 9900 || points[0].Payers != 1 {
		t.Errorf("during the pause: %+v, want 9900 from one payer", points[0])
	}
	if points[1].MRR != 14900 || points[1].Payers != 2 || points[1].Members != 3 {
		t.Errorf("after the pause: %+v, want 14900 from two payers among three members", points[1])
	}
}

func TestTheForecastFollowsTheDuesOfTheRunningMemberships(t *testing.T) {
	client, _ := newBox(t)
	membership := statsOffer(t, client, models.Membership, 10000, 0)
	pack := statsOffer(t, client, models.Pack, 19000, 0)
	statsSub(t, client, client.Create(factories.User), membership, "2026-01-15", "")
	statsSub(t, client, client.Create(factories.User), membership, "2026-02-20", "2026-07-31", func(s *models.Subscription) {
		s.PriceCents, s.CancelledAt = 5000, new(parisAt("2026-06-01 10:00"))
	})
	statsSub(t, client, client.Create(factories.User), membership, "2026-03-10", "", func(s *models.Subscription) {
		s.PriceCents = 7000
		s.PausedFrom, s.PausedUntil = new(on("2026-08-01")), new(on("2026-08-31"))
	})
	statsSub(t, client, client.Create(factories.User), membership, "2026-05-03", "", func(s *models.Subscription) {
		s.PriceCents, s.BillingAnchor = 3000, models.AnchorFirstOfMonth
	})
	statsSub(t, client, client.Create(factories.User), membership, "2026-01-01", "2026-05-31", func(s *models.Subscription) { s.Status = models.Expired })
	statsSub(t, client, client.Create(factories.User), pack, "2026-06-01", "2026-11-30")
	statsPayment(t, client, models.Payment{AmountCents: 2500, Status: "pending", DueDate: new(on("2026-06-10"))})
	statsPayment(t, client, models.Payment{AmountCents: 9999, Status: "pending", DueDate: new(on("2026-05-01"))})

	months, err := actions.Forecast(client.Context(), on("2026-06-10"), 3)
	if err != nil {
		t.Fatal(err)
	}
	want := []actions.ForecastMonth{
		{Month: "2026-06", Scheduled: 15000, Pending: 2500, Total: 17500},
		{Month: "2026-07", Scheduled: 25000, Total: 25000},
		{Month: "2026-08", Scheduled: 13000, Total: 13000},
		{Month: "2026-09", Scheduled: 20000, Total: 20000},
	}
	if len(months) != len(want) {
		t.Fatalf("forecast = %+v, want %+v", months, want)
	}
	for i := range want {
		if months[i] != want[i] {
			t.Errorf("forecast[%d] = %+v, want %+v", i, months[i], want[i])
		}
	}
}

func TestTheMemberFlowCountsArrivalsDeparturesAndRenewals(t *testing.T) {
	client, _ := newBox(t)
	membership := statsOffer(t, client, models.Membership, 9900, 0)
	pack := statsOffer(t, client, models.Pack, 19000, 0)
	trial := statsOffer(t, client, models.Trial, 0, 0)
	newMember := func() models.User { return client.Create(factories.User) }

	statsSub(t, client, newMember(), membership, "2025-01-01", "")     // stays
	statsSub(t, client, newMember(), pack, "2026-01-01", "2026-03-15") // leaves in March
	renewing := newMember()                                            // a new card three days later
	statsSub(t, client, renewing, pack, "2026-01-01", "2026-02-28")    //
	statsSub(t, client, renewing, pack, "2026-03-04", "2026-05-30")    //
	statsSub(t, client, newMember(), membership, "2026-03-10", "")     // arrives
	leaving := statsSub(t, client, newMember(), membership, "2025-06-01", "2026-03-31", func(s *models.Subscription) {
		s.CancelledAt = new(parisAt("2026-03-02 10:00"))
	}) // resiliated, leaves in April
	statsSub(t, client, newMember(), trial, "2026-03-05", "2026-03-06") // a prospect
	back := newMember()                                                 // back after a break
	statsSub(t, client, back, pack, "2026-01-01", "2026-02-10")
	statsSub(t, client, back, membership, "2026-03-20", "")

	flow, err := actions.Flow(client.Context(), actions.Period{From: on("2026-03-01"), Until: on("2026-04-01")}, on("2026-06-10"))
	if err != nil {
		t.Fatal(err)
	}
	want := actions.MemberFlow{ActiveStart: 4, ActiveEnd: 5, New: 2, Lost: 1, Retained: 3}
	if flow != want {
		t.Errorf("flow = %+v, want %+v", flow, want)
	}
	if flow.ChurnPc() != 25 || flow.RetentionPc() != 75 {
		t.Errorf("churn %v%%, retention %v%%, want 25%% and 75%%", flow.ChurnPc(), flow.RetentionPc())
	}

	departures, err := actions.Departures(client.Context(), on("2026-03-20"), 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(departures) != 1 || departures[0].UserID != leaving.UserID || !departures[0].Resiliated || departures[0].LastDay != on("2026-03-31") {
		t.Errorf("departures = %+v, want only the resiliated member on 31/03", departures)
	}
}

func TestClassFillAndAttendanceAddUpByTypeAndWeekday(t *testing.T) {
	client, _ := newBox(t)
	ctx := client.Context()
	coach := client.Create(factories.Coach)
	crossfit := client.Create(factories.ClassType)
	class := func(start string, capacity int64, cancelled bool) models.Class {
		c := models.Class{ClassTypeID: crossfit.ID, CoachID: &coach.ID, StartsAt: parisAt(start), EndsAt: parisAt(start).Add(time.Hour), Capacity: capacity}
		if cancelled {
			c.CancelledAt = new(parisAt(start))
		}
		if err := model.Create(ctx, &c); err != nil {
			t.Fatal(err)
		}
		return c
	}
	book := func(c models.Class, status models.BookingStatus, attendance string, n int) {
		for range n {
			b := models.Booking{ClassID: c.ID, Kind: "dropin", GuestName: "Invité", Status: status}
			if attendance != "" {
				b.Attendance = &attendance
			}
			if err := model.Create(ctx, &b); err != nil {
				t.Fatal(err)
			}
		}
	}
	monday := class("2026-03-02 18:00", 10, false)
	book(monday, models.Booked, "present", 6)
	book(monday, models.Booked, "absent", 2)
	book(monday, models.LateCancel, "", 1)
	book(monday, models.Cancelled, "", 1)
	tuesday := class("2026-03-03 07:00", 5, false)
	book(tuesday, models.Booked, "present", 5)
	book(class("2026-03-04 18:00", 10, true), models.Booked, "", 3)
	book(class("2026-03-30 18:00", 10, false), models.Booked, "", 4) // still to come

	loads, err := actions.ClassLoads(ctx, actions.Period{From: on("2026-03-01"), Until: on("2026-04-01")}, parisAt("2026-03-20 12:00"))
	if err != nil {
		t.Fatal(err)
	}
	stats, err := actions.ClassBreakdown(ctx, loads)
	if err != nil {
		t.Fatal(err)
	}
	total := stats.Total
	if total.Classes != 2 || total.Capacity != 15 || total.Booked != 13 || total.Present != 11 || total.Absent != 2 || total.LateCancels != 1 {
		t.Errorf("total = %+v", total)
	}
	if total.FillPc != 86.7 || total.AttendancePc != 84.6 {
		t.Errorf("fill %v%%, attendance %v%%, want 86.7%% and 84.6%%", total.FillPc, total.AttendancePc)
	}
	if len(stats.ByWeekday) != 2 || stats.ByWeekday[0].Label != "Lundi" || stats.ByWeekday[0].FillPc != 80 || stats.ByWeekday[1].FillPc != 100 {
		t.Errorf("by weekday = %+v", stats.ByWeekday)
	}
	if len(stats.BySlot) != 2 || stats.BySlot[0].Key != "07:00" || stats.BySlot[1].Key != "18:00" {
		t.Errorf("by slot = %+v", stats.BySlot)
	}
	if len(stats.Heatmap) != 2 || stats.Heatmap[0].Weekday != 1 || stats.Heatmap[0].Hour != 18 {
		t.Errorf("heatmap = %+v", stats.Heatmap)
	}
	if len(stats.ByCoach) != 1 || stats.ByCoach[0].Label != coach.Name() || stats.ByCoach[0].Booked != 13 {
		t.Errorf("by coach = %+v", stats.ByCoach)
	}
}

func TestAttendanceAndInactiveMembers(t *testing.T) {
	client, _ := newBox(t)
	ctx := client.Context()
	membership := statsOffer(t, client, models.Membership, 9900, 0)
	regular := client.Create(factories.User)
	statsSub(t, client, regular, membership, "2026-03-01", "")
	newcomer := client.Create(factories.User)
	statsSub(t, client, newcomer, membership, "2026-06-05", "")
	paused := client.Create(factories.User)
	statsSub(t, client, paused, membership, "2026-01-01", "", func(s *models.Subscription) {
		s.Status = models.Paused
		s.PausedFrom, s.PausedUntil = new(on("2026-05-01")), new(on("2026-06-30"))
	})
	crossfit := client.Create(factories.ClassType)
	for _, start := range []string{"2026-03-02 18:00", "2026-03-03 18:00"} {
		c := models.Class{ClassTypeID: crossfit.ID, StartsAt: parisAt(start), EndsAt: parisAt(start).Add(time.Hour), Capacity: 10}
		if err := model.Create(ctx, &c); err != nil {
			t.Fatal(err)
		}
		b := models.Booking{ClassID: c.ID, UserID: &regular.ID, Status: models.Booked}
		if err := model.Create(ctx, &b); err != nil {
			t.Fatal(err)
		}
	}
	now := parisAt("2026-06-10 12:00")

	rows, err := actions.Attendance(ctx, actions.Period{From: on("2026-03-01"), Until: on("2026-04-01")}, on("2026-06-10"), now)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || rows[0].UserID != regular.ID && rows[1].UserID != regular.ID {
		t.Fatalf("attendance = %+v, want the regular and the paused member", rows)
	}
	for _, r := range rows {
		if r.UserID == regular.ID && (r.Visits != 2 || r.PerWeek != 0.5 || r.LastVisit == nil) {
			t.Errorf("regular = %+v, want 2 visits, 0.5 a week", r)
		}
	}

	inactive, err := actions.Inactive(ctx, on("2026-06-10"), now, 14)
	if err != nil {
		t.Fatal(err)
	}
	if len(inactive) != 1 || inactive[0].UserID != regular.ID || inactive[0].Days == nil || *inactive[0].Days != 98 {
		t.Errorf("inactive = %+v, want only the regular, gone for 98 days", inactive)
	}
}

func TestManagersSeeTheStatisticsAndExportThem(t *testing.T) {
	client, _ := newBox(t)
	membership := statsOffer(t, client, models.Membership, 9900, 0)
	sub := statsSub(t, client, client.Create(factories.User), membership, date.Today(client.Context()).AddDays(-40).String(), "")
	statsPayment(t, client, models.Payment{SubscriptionID: &sub.ID, AmountCents: 9900, PaidAt: new(date.Now(client.Context()))})

	client.Get("/statistiques").AssertOK().AssertInertia("Statistics/Index").
		AssertProp("kind", "mois").AssertProp("report.summary.revenue", 9900).AssertProp("report.summary.mrr", 9900)
	client.Get("/statistiques?periode=perso&du=2026-01-01&au=2026-01-31").AssertOK().
		AssertProp("report.period.from", "2026-01-01").AssertProp("report.previous.from", "2025-12-01")
	client.Get("/statistiques/export/revenus").AssertOK().AssertSeeInOrder("Mois", "Formules (€)", "99,00")
	client.Get("/statistiques/export/inconnu").AssertNotFound()

	coach := client.Create(factories.Coach)
	client.ActingAs(&coach).Get("/statistiques").AssertForbidden()
}
