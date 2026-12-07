package feature_test

import (
	"testing"

	"go.laravel.com/db"

	"app/models"
)

func TestTheBoxColoursDressEveryPage(t *testing.T) {
	client, _ := newBox(t)
	form := settingsForm("CrossFit Test")
	form.Set("primary_color", "#1E40AF")
	form.Set("secondary_color", "#f97316")

	client.Post("/parametres", form).AssertFlash("toast", "Paramètres de la box enregistrés")

	client.AssertDatabaseHas("box_settings", db.Values{"primary_color": "#1e40af", "secondary_color": "#f97316"})
	// A dark accent gets white text on it...
	client.Get("/").AssertOK().AssertSee("--color-volt: #1e40af; --color-volt-ink: #ffffff; --color-info: #f97316;")
	client.Get("/").AssertProp("theme.primary", "#1e40af").AssertProp("theme.primary_ink", "#ffffff").
		AssertProp("theme.secondary", "#f97316")
	client.Post("/deconnexion", nil)
	client.Get("/connexion").AssertSee("--color-volt: #1e40af;")
}

func TestTheBoxColoursMustBeHexColours(t *testing.T) {
	client, _ := newBox(t)
	form := settingsForm("CrossFit Test")
	form.Set("primary_color", "red")

	client.Post("/parametres", form).AssertInvalid("primary_color")

	form.Del("primary_color")
	client.Post("/parametres", form)
	client.AssertDatabaseHas("box_settings", db.Values{"primary_color": models.DefaultPrimaryColor})
}
