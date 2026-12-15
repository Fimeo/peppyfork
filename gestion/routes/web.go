package routes

import (
	"net/http"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/features"
	"app/handlers/account"
	"app/handlers/billingsettings"
	"app/handlers/bookings"
	"app/handlers/campaigns"
	"app/handlers/checkinposters"
	"app/handlers/checkins"
	"app/handlers/checkoutlinks"
	"app/handlers/classcancellations"
	"app/handlers/classes"
	"app/handlers/classgenerations"
	"app/handlers/classtypes"
	"app/handlers/classworkouts"
	"app/handlers/dashboard"
	"app/handlers/democharges"
	"app/handlers/demopayments"
	"app/handlers/emails"
	"app/handlers/emailtemplates"
	"app/handlers/exercises"
	"app/handlers/featuresettings"
	"app/handlers/feedposts"
	"app/handlers/gallery"
	"app/handlers/guests"
	"app/handlers/help"
	"app/handlers/history"
	"app/handlers/hours"
	"app/handlers/hoursexports"
	"app/handlers/invoiceemails"
	"app/handlers/invoiceexports"
	"app/handlers/invoices"
	"app/handlers/media"
	"app/handlers/mediapositions"
	"app/handlers/mediatags"
	"app/handlers/memberanonymisations"
	"app/handlers/memberarchives"
	"app/handlers/memberemails"
	"app/handlers/memberexports"
	"app/handlers/memberibans"
	"app/handlers/membernotes"
	"app/handlers/memberpasswords"
	"app/handlers/memberperformances"
	"app/handlers/members"
	"app/handlers/myaccount"
	"app/handlers/mybookings"
	"app/handlers/myclasses"
	"app/handlers/myfeed"
	"app/handlers/mygallery"
	"app/handlers/myinvoices"
	"app/handlers/myoffers"
	"app/handlers/myperformances"
	"app/handlers/myphotos"
	"app/handlers/myphototags"
	"app/handlers/mypurchases"
	"app/handlers/mywods"
	"app/handlers/mywodscores"
	"app/handlers/noshowwaivers"
	"app/handlers/offers"
	"app/handlers/offerversions"
	"app/handlers/passwords"
	"app/handlers/paymentaccounts"
	"app/handlers/paymentexports"
	"app/handlers/paymentrefunds"
	"app/handlers/payments"
	"app/handlers/planning"
	"app/handlers/productrestorations"
	"app/handlers/products"
	"app/handlers/promocodes"
	"app/handlers/prospectaccounts"
	"app/handlers/prospects"
	"app/handlers/prospecttrials"
	"app/handlers/readiness"
	"app/handlers/reminderruns"
	"app/handlers/reminders"
	"app/handlers/salecancellations"
	"app/handlers/salecustomers"
	"app/handlers/sales"
	"app/handlers/scheduletemplates"
	"app/handlers/sessions"
	"app/handlers/settings"
	"app/handlers/shop"
	"app/handlers/staff"
	"app/handlers/statistics"
	"app/handlers/statisticsexports"
	"app/handlers/stockmovements"
	"app/handlers/subscriptioncancellations"
	"app/handlers/subscriptionpauses"
	"app/handlers/subscriptions"
	"app/handlers/support"
	"app/handlers/taskcompletions"
	"app/handlers/tasks"
	"app/handlers/testemails"
	"app/handlers/timeentries"
	"app/handlers/trialrequests"
	"app/handlers/whiteboards"
	"app/handlers/workoutcopies"
	"app/handlers/workoutdays"
	"app/handlers/workoutpublications"
	"app/handlers/workouts"
	"app/handlers/workouttemplates"
	"app/team"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/connexion", sessions.Create).Name("login")
		route.Post("/connexion", sessions.Store)
	})
	route.Post("/deconnexion", sessions.Destroy).Name("logout")

	// The demo stand-in for the provider's payment page, opened by members from their payment email...
	route.Get("/ready", readiness.Show)
	route.Get("/paiement-demo/{subscription}", demopayments.Show).Name("demo-payment").Middleware(middleware.ValidateSignature{})
	route.Post("/paiement-demo/{subscription}", demopayments.Store).Middleware(middleware.ValidateSignature{})
	route.Get("/paiement-demo/paiements/{payment}", democharges.Show).Name("demo-charge").Middleware(middleware.ValidateSignature{})
	route.Post("/paiement-demo/paiements/{payment}", democharges.Store).Middleware(middleware.ValidateSignature{})
	route.Get("/paiement-merci", demopayments.Thanks)

	// The public trial form, linked from the box's website and social networks...
	route.Middleware(features.Require(features.Prospects)).Group(func(route *routing.Router) {
		route.Get("/essai", trialrequests.Create)
		route.Post("/essai", trialrequests.Store)
	})

	// The members' own space: their planning, bookings and account...
	route.Middleware(auth.Authenticate{}, team.Members{}).Group(memberRoutes)

	route.Middleware(auth.Authenticate{}, team.Staff{}).Group(func(route *routing.Router) {
		staffRoutes(route)
		route.Middleware(team.Managers{}).Group(managerRoutes)
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// memberRoutes are the members' own space: the core, then each optional feature's pages.
func memberRoutes(route *routing.Router) {
	route.Get("/espace", myclasses.Index)
	route.Get("/espace/aide", help.Index)
	route.Get("/espace/cours/{class}", myclasses.Show)
	route.Post("/espace/cours/{class}/reservations", mybookings.Store)
	route.Delete("/espace/reservations/{booking}", mybookings.Destroy)
	route.Get("/espace/compte", myaccount.Show)
	route.Put("/espace/compte", myaccount.Update)
	route.Put("/espace/mot-de-passe", passwords.Update)

	optional(route, features.Checkin, func(route *routing.Router) {
		route.Get("/espace/checkin", checkins.Index).Name("checkin")
		route.Post("/espace/checkin", checkins.Store)
	})
	optional(route, features.Feed, func(route *routing.Router) {
		route.Get("/espace/actus", myfeed.Index)
		route.Get("/espace/actus/{post}", myfeed.Show)
	})
	optional(route, features.Performances, func(route *routing.Router) {
		route.Get("/espace/performances", myperformances.Index)
		route.Post("/espace/performances", myperformances.Store)
		route.Put("/espace/performances/{performance}", myperformances.Update)
		route.Delete("/espace/performances/{performance}", myperformances.Destroy)
		route.Get("/espace/wods/{workout}", mywods.Show)
		route.Post("/espace/wods/{workout}/scores", mywodscores.Store)
	})
	optional(route, features.Gallery, func(route *routing.Router) {
		route.Post("/espace/cours/{class}/photos", myphotos.Store).Limits(support.PhotoLimits).Timeout(5 * time.Minute)
		route.Delete("/espace/photos/{media}", myphotos.Destroy)
		route.Post("/espace/photos/{media}/identifications", myphototags.Store)
		route.Delete("/espace/identifications/{tag}", myphototags.Destroy)
		route.Get("/espace/galerie", mygallery.Index)
	})
	optional(route, features.OnlineSales, func(route *routing.Router) {
		route.Get("/espace/formules", myoffers.Index)
		route.Post("/espace/achats", mypurchases.Store)
	})
	optional(route, features.Invoices, func(route *routing.Router) {
		route.Get("/espace/factures", myinvoices.Index)
		route.Get("/espace/factures/{invoice}", myinvoices.Show)
	})
}

// staffRoutes are open to coaches as well as managers: running classes, programming, selling.
func staffRoutes(route *routing.Router) {
	route.Get("/", dashboard.Show).Name("dashboard")
	route.Get("/aide", help.Index)

	route.Get("/planning", planning.Index)
	route.Get("/cours/{class}", classes.Show)
	route.Put("/cours/{class}", classes.Update)
	route.Post("/cours/{class}/inscriptions", bookings.Store)
	route.Post("/cours/{class}/invites", guests.Store)
	route.Patch("/inscriptions/{booking}", bookings.Update)
	route.Delete("/inscriptions/{booking}", bookings.Destroy)

	route.Get("/adherents", members.Index)
	route.Get("/adherents/{member}", members.Show)

	route.Get("/compte", account.Show)
	route.Put("/compte/mot-de-passe", passwords.Update)

	optional(route, features.Checkin, func(route *routing.Router) {
		route.Get("/checkin/affiche", checkinposters.Show)
	})
	optional(route, features.Programming, func(route *routing.Router) {
		route.Post("/cours/{class}/seance", classworkouts.Store)
		route.Get("/programmation", workouts.Index)
		route.Get("/programmation/tableau", whiteboards.Show)
		route.Get("/programmation/jours/{day}", workoutdays.Show)
		route.Post("/programmation/copies", workoutcopies.Store)
		route.Post("/programmation", workouts.Store)
		route.Put("/programmation/{workout}", workouts.Update)
		route.Post("/programmation/bibliotheque", workouttemplates.Store)
		route.Delete("/programmation/bibliotheque/{template}", workouttemplates.Destroy)
		route.Delete("/programmation/{workout}", workouts.Destroy)
	})
	optional(route, features.Gallery, func(route *routing.Router) {
		route.Get("/galerie", gallery.Index)
		route.Post("/medias", media.Store).Limits(support.PhotoLimits).Timeout(5 * time.Minute)
		route.Put("/medias/{media}", media.Update)
		route.Delete("/medias/{media}", media.Destroy)
		route.Put("/medias/{media}/position", mediapositions.Update)
		route.Post("/medias/{media}/identifications", mediatags.Store)
		route.Delete("/identifications/{tag}", mediatags.Destroy)
	})
	optional(route, features.Performances, func(route *routing.Router) {
		route.Post("/adherents/{member}/performances", memberperformances.Store)
		route.Delete("/performances/{performance}", memberperformances.Destroy)
		route.Get("/mouvements", exercises.Index)
		route.Post("/mouvements", exercises.Store)
	})
	optional(route, features.MemberNotes, func(route *routing.Router) {
		route.Post("/adherents/{member}/notes", membernotes.Store)
		route.Put("/notes/{note}", membernotes.Update)
		route.Delete("/notes/{note}", membernotes.Destroy)
	})
	optional(route, features.NoShows, func(route *routing.Router) {
		route.Post("/absences/{absence}/levee", noshowwaivers.Store)
	})
	optional(route, features.Tasks, func(route *routing.Router) {
		route.Get("/taches", tasks.Index)
		route.Post("/taches", tasks.Store)
		route.Put("/taches/{task}", tasks.Update)
		route.Delete("/taches/{task}", tasks.Destroy)
		route.Post("/taches/{task}/fait", taskcompletions.Store)
		route.Delete("/taches/{task}/fait", taskcompletions.Destroy)
	})
	optional(route, features.Shop, func(route *routing.Router) {
		route.Get("/boutique", shop.Index)
		route.Post("/ventes", sales.Store)
		route.Put("/ventes/{sale}/client", salecustomers.Update)
	})
	optional(route, features.Feed, func(route *routing.Router) {
		route.Get("/feed", feedposts.Index)
		route.Post("/feed", feedposts.Store)
		route.Put("/feed/{post}", feedposts.Update)
		route.Delete("/feed/{post}", feedposts.Destroy)
	})
	optional(route, features.Prospects, func(route *routing.Router) {
		route.Get("/prospects", prospects.Index)
	})
	optional(route, features.TimeTracking, func(route *routing.Router) {
		route.Get("/heures", hours.Index)
		route.Get("/heures/export", hoursexports.Show)
		route.Post("/heures", timeentries.Store)
		route.Delete("/heures/{entry}", timeentries.Destroy)
	})
}

// managerRoutes change the box's business: members, money, team, settings.
func managerRoutes(route *routing.Router) {
	route.Post("/cours", classes.Store)
	route.Post("/cours/{class}/annulation", classcancellations.Store)
	route.Get("/planning/modeles", scheduletemplates.Index)
	route.Post("/planning/modeles", scheduletemplates.Store)
	route.Put("/planning/modeles/{template}", scheduletemplates.Update)
	route.Delete("/planning/modeles/{template}", scheduletemplates.Destroy)
	route.Post("/planning/generation", classgenerations.Store)
	route.Post("/types-cours", classtypes.Store)
	route.Put("/types-cours/{type}", classtypes.Update)

	route.Post("/adherents", members.Store)
	route.Put("/adherents/{member}", members.Update)
	route.Post("/adherents/{member}/archive", memberarchives.Store)
	route.Delete("/adherents/{member}/archive", memberarchives.Destroy)
	route.Post("/adherents/{member}/anonymisation", memberanonymisations.Store)
	route.Get("/adherents/{member}/export", memberexports.Show)
	route.Put("/adherents/{member}/iban", memberibans.Update)
	route.Post("/adherents/{member}/mot-de-passe", memberpasswords.Store)
	route.Post("/adherents/{member}/emails", memberemails.Store)
	route.Post("/adherents/{member}/abonnements", subscriptions.Store)
	route.Put("/abonnements/{subscription}", subscriptions.Update)
	route.Post("/abonnements/{subscription}/pause", subscriptionpauses.Store)
	route.Delete("/abonnements/{subscription}/pause", subscriptionpauses.Destroy)
	route.Post("/abonnements/{subscription}/resiliation", subscriptioncancellations.Store)
	route.Post("/abonnements/{subscription}/lien-paiement", checkoutlinks.Store)

	route.Get("/paiements", payments.Index)
	route.Get("/paiements/export", paymentexports.Show)
	route.Post("/paiements", payments.Store)
	route.Patch("/paiements/{payment}", payments.Update)
	route.Post("/paiements/{payment}/remboursements", paymentrefunds.Store)

	route.Get("/formules", offers.Index)
	route.Post("/formules", offers.Store)
	route.Put("/formules/{offer}", offers.Update)
	route.Post("/formules/{offer}/versions", offerversions.Store)

	route.Get("/emails", emails.Index)
	route.Put("/emails/modeles/{template}", emailtemplates.Update)
	route.Post("/emails/test", testemails.Store)

	route.Get("/equipe", staff.Index)
	route.Post("/equipe", staff.Store)
	route.Put("/equipe/{member}", staff.Update)
	route.Post("/equipe/{member}/mot-de-passe", memberpasswords.Store)

	route.Get("/historique", history.Index)
	route.Get("/parametres", settings.Show)
	route.Post("/parametres", settings.Update)
	route.Get("/parametres/facturation", billingsettings.Show)
	route.Put("/parametres/facturation", billingsettings.Update)
	route.Post("/parametres/paiement-en-ligne", paymentaccounts.Store)
	route.Get("/parametres/paiement-en-ligne", paymentaccounts.Show)
	route.Get("/parametres/fonctionnalites", featuresettings.Index)
	route.Put("/parametres/fonctionnalites/{feature}", featuresettings.Update)

	optional(route, features.Programming, func(route *routing.Router) {
		route.Put("/programmation/semaine/publication", workoutpublications.Update)
	})
	optional(route, features.Performances, func(route *routing.Router) {
		route.Put("/mouvements/{exercise}", exercises.Update)
		route.Delete("/mouvements/{exercise}", exercises.Destroy)
	})
	optional(route, features.Invoices, func(route *routing.Router) {
		route.Get("/factures", invoices.Index)
		route.Get("/factures/export", invoiceexports.Show)
		route.Get("/factures/{invoice}", invoices.Show)
		route.Post("/factures/{invoice}/envoi", invoiceemails.Store)
	})
	optional(route, features.OnlineSales, func(route *routing.Router) {
		route.Get("/formules/codes-promo", promocodes.Index)
		route.Post("/formules/codes-promo", promocodes.Store)
		route.Put("/formules/codes-promo/{promo}", promocodes.Update)
	})
	optional(route, features.Shop, func(route *routing.Router) {
		route.Post("/produits", products.Store)
		route.Put("/produits/{product}", products.Update)
		route.Delete("/produits/{product}", products.Destroy)
		route.Post("/produits/{product}/restauration", productrestorations.Store)
		route.Post("/produits/{product}/stock", stockmovements.Store)
		route.Post("/ventes/{sale}/annulation", salecancellations.Store)
	})
	optional(route, features.Reminders, func(route *routing.Router) {
		route.Post("/emails/campagnes", campaigns.Store)
		route.Get("/relances", reminders.Index)
		route.Post("/relances", reminders.Store)
		route.Put("/relances/{reminder}", reminders.Update)
		route.Post("/relances/{reminder}/envoi", reminderruns.Store)
	})
	optional(route, features.Prospects, func(route *routing.Router) {
		route.Post("/prospects", prospects.Store)
		route.Put("/prospects/{prospect}", prospects.Update)
		route.Delete("/prospects/{prospect}", prospects.Destroy)
		route.Post("/prospects/{prospect}/essai", prospecttrials.Store)
		route.Post("/prospects/{prospect}/compte", prospectaccounts.Store)
	})
	optional(route, features.Statistics, func(route *routing.Router) {
		route.Get("/statistiques", statistics.Index)
		route.Get("/statistiques/export/{table}", statisticsexports.Show)
	})
}

// optional registers the routes of a feature the box may have off: they answer 404 then.
func optional(route *routing.Router, flag features.Flag, routes func(*routing.Router)) {
	route.Middleware(features.Require(flag)).Group(routes)
}
