package shop

import (
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

type Summary struct {
	MonthCents  int64 `json:"month_cents"`
	MonthMargin int64 `json:"month_margin"`
	MonthSales  int64 `json:"month_sales"`
	StockValue  int64 `json:"stock_value"`
}

func Index(r *web.Request) *web.Response {
	products, err := model.Query[models.Product]().WhereNull("archived_at").OrderBy("category").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	archived, err := model.Query[models.Product]().WhereNotNull("archived_at").OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	sales, err := model.Query[models.Sale]().With("items", "seller", "user", "payment").Latest("id").Limit(40).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	movements, err := model.Query[models.StockMovement]().With("product", "author").Latest("id").Limit(40).Get(r)
	if err != nil {
		return web.Fail(err)
	}

	cost := map[int64]int64{}
	var summary Summary
	for _, p := range products {
		cost[p.ID] = p.CostCents
		if p.TrackStock {
			summary.StockValue += max(p.Stock, 0) * p.CostCents
		}
	}
	monthStart := date.FirstOfMonth(date.Now(r))
	monthSales, err := model.Query[models.Sale]().With("items").WhereEq("status", "paid").WhereGe("created_at", monthStart).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for _, p := range archived {
		cost[p.ID] = p.CostCents
	}
	for _, s := range monthSales {
		summary.MonthSales++
		summary.MonthCents += s.TotalCents
		for _, item := range s.Items {
			summary.MonthMargin += item.Quantity * (item.UnitPriceCents - cost[item.ProductID])
		}
	}
	return inertia.Render("Shop/Index", inertia.Props{"products": products, "archived": archived, "sales": sales, "movements": movements, "summary": summary})
}
