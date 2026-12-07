package products

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/support"
	"app/models"
)

type Form struct {
	Name              string `json:"name"`
	Category          string `json:"category"`
	SKU               string `json:"sku"`
	PriceCents        int64  `json:"price_cents"`
	CostCents         int64  `json:"cost_cents"`
	Stock             int64  `json:"stock"`
	LowStockThreshold int64  `json:"low_stock_threshold"`
	Active            bool   `json:"active"`
}

func (f *Form) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.Category, rule.Max(60)),
		rule.Field(&f.SKU, rule.Max(40)),
		rule.Field(&f.PriceCents, rule.Required, rule.Min(0)),
		rule.Field(&f.CostCents, rule.Min(0)),
		rule.Field(&f.Stock, rule.Min(0)),
		rule.Field(&f.LowStockThreshold, rule.Min(0)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[Form]()
	if err != nil {
		return web.Fail(err)
	}
	p := models.Product{Name: form.Name, Category: form.Category, SKU: form.SKU, PriceCents: form.PriceCents,
		CostCents: form.CostCents, LowStockThreshold: form.LowStockThreshold, Active: form.Active}
	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &p); err != nil {
			return err
		}
		if form.Stock > 0 {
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
	return support.Outcome(r, model.Update(r, &p, db.Values{"name": form.Name, "category": form.Category, "sku": form.SKU,
		"price_cents": form.PriceCents, "cost_cents": form.CostCents, "low_stock_threshold": form.LowStockThreshold,
		"active": form.Active}), "Produit modifié")
}
