package products

import (
	"context"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

// maxPriceCents caps a product at 10 000 €: past it, the amount is a typo, not a price...
const maxPriceCents = 1_000_000

type Form struct {
	Name              string `json:"name"`
	Category          string `json:"category"`
	SKU               string `json:"sku"`
	PriceCents        int64  `json:"price_cents"`
	CostCents         int64  `json:"cost_cents"`
	Stock             int64  `json:"stock"`
	LowStockThreshold int64  `json:"low_stock_threshold"`
	Active            bool   `json:"active"`
	TrackStock        bool   `json:"track_stock"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.SKU, rule.Max(40)),
		rule.Field(&f.PriceCents, rule.Required, rule.Between(0, maxPriceCents)),
		rule.Field(&f.CostCents, rule.Between(0, maxPriceCents)),
		rule.Field(&f.Stock, rule.Between(0, 100000)),
		rule.Field(&f.LowStockThreshold, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	p := models.Product{Name: form.Name, Category: form.Category, SKU: form.SKU, PriceCents: form.PriceCents,
		CostCents: form.CostCents, LowStockThreshold: form.LowStockThreshold, Active: form.Active, TrackStock: form.TrackStock}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
		if form.TrackStock && form.Stock > 0 {
			return actions.MoveStock(ctx, p, form.Stock, "purchase", "Stock initial")
		}
		return nil
	})
	return support.Outcome(r, err, "Produit ajouté")
}

// Update changes the product sheet; the stock itself only moves through stock movements.
func Update(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	values := db.Values{"name": form.Name, "category": form.Category, "sku": form.SKU,
		"price_cents": form.PriceCents, "cost_cents": form.CostCents, "low_stock_threshold": form.LowStockThreshold,
		"active": form.Active, "track_stock": form.TrackStock}
	err = db.Transaction(r, func(ctx context.Context) error {
		p, err := model.Query[models.Product]().LockForUpdate().Find(ctx, p.ID)
		if err != nil {
			return err
		}
		// An untracked product has no stock: what was counted leaves the books with a movement, so
		// tracking it again starts from a fresh count rather than a forgotten one.
		if p.TrackStock && !form.TrackStock && p.Stock != 0 {
			movement := models.StockMovement{ProductID: p.ID, Delta: -p.Stock, Reason: "adjust", Note: "Suivi du stock désactivé"}
			if user := models.CurrentUser(ctx); user != nil {
				movement.AuthorID = &user.ID
			}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
			values["stock"] = 0
		}
		return model.Update(ctx, &p, values)
	})
	return support.Outcome(r, err, "Produit modifié")
}

// Destroy removes a product from the shop: one that was sold is archived, so its sales and the
// accounting keep it, and one never sold is deleted with its stock history.
func Destroy(r *web.Request) *web.Response {
	p, err := model.FromRoute[models.Product](r, "product")
	if err != nil {
		return web.Fail(err)
	}
	sold, err := model.Query[models.SaleItem]().WhereEq("product_id", p.ID).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if sold {
		err := model.Update(r, &p, db.Values{"archived_at": date.Now(r), "active": false})
		return support.Outcome(r, err, p.Name+" archivé : il reste dans l'historique des ventes")
	}
	return support.Outcome(r, model.Delete(r, &p), p.Name+" supprimé")
}
