package testemails

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Key string `json:"key"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Key, rule.Required, rule.Exists("email_templates", "key")))
}

// Store sends the template to the person testing it, filled with sample values.
func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	me := models.CurrentUser(r)
	sample := map[string]string{
		"nom": me.LastName, "email": me.Email, "mot_de_passe": "Exemple123", "code": "482913", "minutes": "10", "cours": "CrossFit", "date": "lundi 12 janvier",
		"heure": "18h00", "delai": "4", "raison": "Coach malade.", "ancienne_date": "dimanche 11 janvier", "ancienne_heure": "10h00",
		"formule": "Illimité", "fin": "samedi 31 janvier", "montant": "99 €",
		"libelle": "Illimité · janvier", "lien": "https://exemple.fr/paiement", "titre": "Compétition interne", "texte": "Inscriptions ouvertes !",
		"jours": "14", "recent": "3", "avant": "8", "produit": "Whey 1 kg", "stock": "2", "sujet": "Message de test", "message": "Ceci est un test.",
		"telephone": "06 12 34 56 78", "essai": "CrossFit le lundi 12 janvier à 18h00",
	}
	err = actions.SendTest(r, form.Key, *me, sample)
	return support.Outcome(r, err, "E-mail de test envoyé à "+me.Email)
}
