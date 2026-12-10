// Package features holds the box's optional features. The core (planning, bookings, members,
// formulas, payments, team, settings) is always there; everything else is a flag the box turns
// on, stored per box in the features table, so each feature can be tried on its own.
package features

import (
	"context"
	"database/sql"
	"errors"
	"net/http"

	"go.laravel.com/feature"
	"go.laravel.com/middleware"
	"go.laravel.com/web"

	"app/models"
)

// Flag is an optional feature of a box. A box never turned on has it off.
type Flag = *feature.Flag[*models.BoxSettings, bool]

func define(name string) Flag {
	return feature.Define(name, func(context.Context, *models.BoxSettings) (bool, error) { return false, nil })
}

var (
	Programming  = define("programming")
	Performances = define("performances")
	Checkin      = define("checkin")
	Gallery      = define("gallery")
	Feed         = define("feed")
	Shop         = define("shop")
	OnlineSales  = define("online_sales")
	Prospects    = define("prospects")
	Invoices     = define("invoices")
	Dunning      = define("dunning")
	NoShows      = define("no_shows")
	MemberNotes  = define("member_notes")
	Tasks        = define("tasks")
	Statistics   = define("statistics")
	Reminders    = define("reminders")
	TimeTracking = define("time_tracking")
	MemberAPI    = define("member_api")
	LoginCodes   = define("login_codes")
)

// Info describes a feature for the team: what turning it on brings.
type Info struct {
	Flag  Flag
	Label string
	About string
}

var Catalogue = []Info{
	{Programming, "Programmation", "Séances du jour par type de cours, tableau, WOD montré aux adhérents"},
	{Performances, "Mouvements & perfs", "Catalogue de mouvements, records des adhérents, scores et classement des WOD"},
	{Checkin, "Pointage", "Les adhérents valident leur présence par QR code ou position, affiche de l'entrée"},
	{Gallery, "Galerie photos", "Photos des cours et des WOD, identifications"},
	{Feed, "Actus", "Fil d'actus de la box, envoyé par e-mail aux adhérents"},
	{Shop, "Boutique & stock", "Produits, ventes à l'accueil, stock"},
	{OnlineSales, "Vente en ligne", "Achat de formules, drop-ins et essais depuis l'espace adhérent, codes promo"},
	{Prospects, "Prospects", "Suivi des prospects et formulaire d'essai public /essai"},
	{Invoices, "Factures", "Factures et avoirs numérotés, PDF, export comptable"},
	{Dunning, "Relances d'impayés", "E-mails de relance et suspension des réservations après un paiement refusé"},
	{NoShows, "Pénalités d'absence", "Séance décomptée, frais et suspension après des absences"},
	{MemberNotes, "Notes adhérent", "Notes de l'équipe sur la fiche, rappels épinglés aux cours"},
	{Tasks, "Tâches", "Tâches de l'équipe et relances de suivi automatiques"},
	{Statistics, "Statistiques", "Tableaux de bord, exports CSV"},
	{Reminders, "Campagnes & relances", "E-mails à un groupe d'adhérents, relances d'inactivité et anniversaires"},
	{TimeTracking, "Temps de travail", "Heures des coachs et export"},
	{MemberAPI, "API adhérent & Peppy+", "API REST /api/v1 et interface Peppy+ /plus/"},
	{LoginCodes, "Connexion par code", "Code reçu par e-mail ou SMS pour se connecter à l'API (avec l'API adhérent)"},
}

func All() []feature.Definition {
	all := make([]feature.Definition, len(Catalogue))
	for i, info := range Catalogue {
		all[i] = info.Flag
	}
	return all
}

// On tells whether the box has the feature turned on. With no box set up yet, nothing is on.
func On(ctx context.Context, flag Flag) (bool, error) {
	box, err := models.Box(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return feature.For(&box).Active(ctx, flag)
}

// Of lists the box's features by name, on or off, for the pages to show or hide what they bring.
func Of(ctx context.Context) (map[string]bool, error) {
	flags := map[string]bool{}
	box, err := models.Box(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return flags, nil
	}
	if err != nil {
		return nil, err
	}
	values, err := feature.For(&box).All(ctx)
	if err != nil {
		return nil, err
	}
	for name, value := range values {
		flags[name] = value == true
	}
	return flags, nil
}

// Require answers 404 on a route whose feature the box has off, as if it did not exist.
func Require(flag Flag) web.Middleware {
	return middleware.RequireFeature(flag).For(func(r *web.Request) (*models.BoxSettings, error) {
		box, err := models.Box(r)
		return &box, err
	}).Otherwise(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}

// EnableAll turns every optional feature on for the box, like the demo box shows them...
func EnableAll(ctx context.Context, box *models.BoxSettings) error {
	for _, info := range Catalogue {
		if err := feature.For(box).Activate(ctx, info.Flag); err != nil {
			return err
		}
	}
	return nil
}

// Requires names, for a feature that only works with another, the one it needs.
var Requires = map[string]Flag{LoginCodes.Name(): MemberAPI}

// Find is the catalogue entry of a feature, by its name.
func Find(name string) (Info, bool) {
	for _, info := range Catalogue {
		if info.Flag.Name() == name {
			return info, true
		}
	}
	return Info{}, false
}
