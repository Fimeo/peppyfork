package actions

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// NormalizeCode is a promo code as the box stores it, whatever the case it was typed in.
func NormalizeCode(code string) string {
	return strings.ToUpper(strings.TrimSpace(code))
}

// PromoFor finds the promo code typed for member's offer and checks each of its rules...
func PromoFor(ctx context.Context, typed string, member models.User, offer models.Offer) (models.PromoCode, error) {
	code := NormalizeCode(typed)
	promo, err := model.Query[models.PromoCode]().WhereEq("code", code).First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return promo, refuse("Code promo %s inconnu", code)
	}
	if err != nil {
		return promo, err
	}
	if !promo.Active {
		return promo, refuse("Le code %s n'est plus actif", code)
	}
	today, err := boxToday(ctx)
	if err != nil {
		return promo, err
	}
	if promo.StartsOn != nil && today.Before(*promo.StartsOn) {
		return promo, refuse("Le code %s n'est valable qu'à partir du %s", code, promo.StartsOn.Format("02/01/2006"))
	}
	if promo.EndsOn != nil && today.After(*promo.EndsOn) {
		return promo, refuse("Le code %s a expiré le %s", code, promo.EndsOn.Format("02/01/2006"))
	}
	if len(promo.OfferIDs.V) > 0 {
		versions, err := offerVersions(ctx)
		if err != nil {
			return promo, err
		}
		if !promo.CoversOffer(offer, versions) {
			return promo, refuse("Le code %s ne s'applique pas à la formule %s", code, offer.Name)
		}
	}
	// A checkout left unpaid does not use the code up: only the subscriptions it opened do...
	used := func() *model.Builder[models.Subscription] {
		return model.Query[models.Subscription]().WhereEq("promo_code_id", promo.ID).WhereNe("status", models.Pending)
	}
	if promo.MaxUses != nil {
		n, err := used().Count(ctx)
		if err != nil {
			return promo, err
		}
		if int64(n) >= *promo.MaxUses {
			return promo, refuse("Le code %s est épuisé", code)
		}
	}
	if promo.OncePerMember {
		again, err := used().WhereEq("user_id", member.ID).Exists(ctx)
		if err != nil {
			return promo, err
		}
		if again {
			return promo, refuse("Le code %s a déjà été utilisé sur ce compte", code)
		}
	}
	if promo.FirstSubscriptionOnly {
		subscribed, err := HasSubscribed(ctx, member.ID)
		if err != nil {
			return promo, err
		}
		if subscribed {
			return promo, refuse("Le code %s est réservé à un premier abonnement", code)
		}
	}
	return promo, nil
}

// HasSubscribed tells whether a member already had a formula, beyond a trial or a drop-in and
// beyond a checkout never paid...
func HasSubscribed(ctx context.Context, memberID int64) (bool, error) {
	return model.Query[models.Subscription]().WhereEq("user_id", memberID).WhereNe("status", models.Pending).
		WhereRaw("offer_id in (select id from offers where kind in ('membership','pack'))").Exists(ctx)
}

// offerVersions maps each replaced formula to the version that replaced it.
func offerVersions(ctx context.Context) (map[int64]int64, error) {
	replaced, err := model.Query[models.Offer]().WhereNotNull("replaced_by_id").Get(ctx)
	versions := make(map[int64]int64, len(replaced))
	for _, o := range replaced {
		versions[o.ID] = *o.ReplacedByID
	}
	return versions, err
}
