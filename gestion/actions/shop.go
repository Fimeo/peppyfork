package actions

import (
	"context"
	"fmt"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type CartLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

type NewSale struct {
	Lines         []CartLine
	UserID        *int64
	CustomerName  string
	PaymentMethod string
	Note          string
}

var ErrEmptyCart = refuse("Le panier est vide")

// Sell records a sale at the counter: it takes the items out of stock, logs the movements and
// the payment, and warns the team when a product runs low...
func Sell(ctx context.Context, in NewSale) (models.Sale, error) {
	var sale models.Sale
	if len(in.Lines) == 0 {
		return sale, ErrEmptyCart
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		seller := models.CurrentUser(ctx)
		sale = models.Sale{UserID: in.UserID, CustomerName: in.CustomerName, PaymentMethod: in.PaymentMethod, Note: in.Note, Status: "paid"}
		if seller != nil {
			sale.SellerID = &seller.ID
		}
		var items []models.SaleItem
		var low []models.Product
		for _, line := range in.Lines {
			if line.Quantity <= 0 {
				continue
			}
			product, err := model.Query[models.Product]().LockForUpdate().Find(ctx, line.ProductID)
			if err != nil {
				return fmt.Errorf("produit %d : %w", line.ProductID, err)
			}
			if product.Stock < line.Quantity {
				return refuse("Stock insuffisant pour %s (%d en stock)", product.Name, product.Stock)
			}
			items = append(items, models.SaleItem{ProductID: product.ID, Name: product.Name, Quantity: line.Quantity, UnitPriceCents: product.PriceCents})
			sale.TotalCents += product.PriceCents * line.Quantity
			wasLow := product.IsLow()
			if err := model.Decrement(ctx, &product, "stock", line.Quantity); err != nil {
				return err
			}
			if product.IsLow() && !wasLow {
				low = append(low, product)
			}
		}
		if len(items) == 0 {
			return ErrEmptyCart
		}
		if err := model.Create(ctx, &sale); err != nil {
			return err
		}
		for i := range items {
			items[i].SaleID = sale.ID
			movement := models.StockMovement{ProductID: items[i].ProductID, Delta: -items[i].Quantity, Reason: "sale", SaleID: &sale.ID}
			if seller != nil {
				movement.AuthorID = &seller.ID
			}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		if err := model.CreateMany(ctx, items); err != nil {
			return err
		}
		payment := models.Payment{UserID: in.UserID, SaleID: &sale.ID, AmountCents: sale.TotalCents, Status: "paid",
			Method: in.PaymentMethod, Label: "Boutique · vente n°" + strconv.FormatInt(sale.ID, 10), PaidAt: new(date.Now(ctx))}
		// "account" puts the sale on the member's tab, to settle later with Payments...
		if in.PaymentMethod == "account" {
			if in.UserID == nil {
				return refuse("Choisis l'adhérent pour mettre la vente sur son compte")
			}
			payment.Status, payment.Method, payment.PaidAt = "pending", "", nil
		}
		if err := model.Create(ctx, &payment); err != nil {
			return err
		}
		sale.Items = items
		return alertLowStock(ctx, low)
	})

	return sale, err
}

// CancelSale puts the items back in stock and refunds the payment...
func CancelSale(ctx context.Context, sale models.Sale) error {
	if sale.Status == "cancelled" {
		return nil
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		items, err := model.Query[models.SaleItem]().WhereEq("sale_id", sale.ID).Get(ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			if _, err := model.Query[models.Product]().WhereEq("id", item.ProductID).Increment(ctx, "stock", item.Quantity); err != nil {
				return err
			}
			movement := models.StockMovement{ProductID: item.ProductID, Delta: item.Quantity, Reason: "sale_cancel", SaleID: &sale.ID}
			if user := models.CurrentUser(ctx); user != nil {
				movement.AuthorID = &user.ID
			}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		if _, err := model.Query[models.Payment]().WhereEq("sale_id", sale.ID).Update(ctx, db.Values{"status": "refunded"}); err != nil {
			return err
		}
		return model.Update(ctx, &sale, db.Values{"status": "cancelled"})
	})
}

// MoveStock records stock coming in (delivery), going out (loss) or a count correction...
func MoveStock(ctx context.Context, product models.Product, delta int64, reason, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if product.Stock+delta < 0 {
			return refuse("Le stock de %s ne peut pas devenir négatif", product.Name)
		}
		movement := models.StockMovement{ProductID: product.ID, Delta: delta, Reason: reason, Note: note}
		if user := models.CurrentUser(ctx); user != nil {
			movement.AuthorID = &user.ID
		}
		if err := model.Create(ctx, &movement); err != nil {
			return err
		}
		wasLow := product.IsLow()
		if err := model.Increment(ctx, &product, "stock", delta); err != nil {
			return err
		}
		if product.IsLow() && !wasLow {
			return alertLowStock(ctx, []models.Product{product})
		}
		return nil
	})
}

func alertLowStock(ctx context.Context, products []models.Product) error {
	if len(products) == 0 {
		return nil
	}
	admins, err := model.Query[models.User]().Scope(models.ActiveStaff).WhereIn("role", []models.Role{models.Owner, models.Admin}).Get(ctx)
	if err != nil {
		return err
	}
	for _, p := range products {
		for _, admin := range admins {
			if err := Notify(ctx, "low_stock", admin, map[string]string{"produit": p.Name, "stock": strconv.FormatInt(p.Stock, 10)}); err != nil {
				return err
			}
		}
	}
	return nil
}
