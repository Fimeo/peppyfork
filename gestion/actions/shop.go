package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

type CartLine struct {
	ProductID int64 `json:"product_id"`
	Quantity  int64 `json:"quantity"`
}

func (l *CartLine) Rules() validation.Rules {
	return validation.For(l,
		rule.Field(&l.ProductID, rule.Required, rule.Exists("products", "id")),
		rule.Field(&l.Quantity, rule.Required, rule.Between(1, 999)),
	)
}

type NewSale struct {
	Lines         []CartLine
	UserID        *int64
	CustomerName  string
	PaymentMethod string
	Note          string
}

var (
	ErrEmptyCart  = refuse("Le panier est vide")
	ErrNoCustomer = refuse("Indique l'adhérent ou le nom du client")
)

// Sell records a sale at the counter: it takes the items out of stock, logs the movements and
// the payment, and warns the team when a product runs low...
func Sell(ctx context.Context, in NewSale) (models.Sale, error) {
	var sale models.Sale
	if len(in.Lines) == 0 {
		return sale, ErrEmptyCart
	}
	customer, err := customerName(ctx, in.UserID, in.CustomerName)
	if err != nil {
		return sale, err
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		seller := models.CurrentUser(ctx)
		sale = models.Sale{UserID: in.UserID, CustomerName: customer, PaymentMethod: in.PaymentMethod, Note: in.Note, Status: "paid"}
		if seller != nil {
			sale.SellerID = &seller.ID
		}
		var items []models.SaleItem
		var low []models.Product
		stocked := map[int64]bool{}
		for _, line := range in.Lines {
			if line.Quantity <= 0 {
				continue
			}
			product, err := model.Query[models.Product]().LockForUpdate().Find(ctx, line.ProductID)
			if err != nil {
				return fmt.Errorf("produit %d : %w", line.ProductID, err)
			}
			if !product.Active || product.ArchivedAt != nil {
				return refuse("%s n'est plus en vente", product.Name)
			}
			items = append(items, models.SaleItem{ProductID: product.ID, Name: product.Name, Quantity: line.Quantity,
				UnitPriceCents: product.PriceCents, UnitCostCents: product.CostCents})
			sale.TotalCents += product.PriceCents * line.Quantity
			if !product.TrackStock {
				continue
			}
			if product.Stock < line.Quantity {
				return refuse("Stock insuffisant pour %s (%d en stock)", product.Name, product.Stock)
			}
			stocked[product.ID] = true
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
			if !stocked[items[i].ProductID] {
				continue
			}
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
			Method: in.PaymentMethod, Label: saleLabel(sale.ID, items), PaidAt: new(date.Now(ctx))}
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

// CancelSale puts the items back in stock and settles the payment: refunded when it was paid,
// cancelled when it was still owed on the member's account...
func CancelSale(ctx context.Context, sale models.Sale) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		sale, err := model.Query[models.Sale]().LockForUpdate().Find(ctx, sale.ID)
		if err != nil {
			return err
		}
		if sale.Status == "cancelled" {
			return nil
		}
		items, err := model.Query[models.SaleItem]().WhereEq("sale_id", sale.ID).Get(ctx)
		if err != nil {
			return err
		}
		for _, item := range items {
			restocked, err := model.Query[models.Product]().WhereEq("id", item.ProductID).WhereEq("track_stock", true).Increment(ctx, "stock", item.Quantity)
			if err != nil {
				return err
			}
			if restocked == 0 {
				continue
			}
			movement := models.StockMovement{ProductID: item.ProductID, Delta: item.Quantity, Reason: "sale_cancel", SaleID: &sale.ID}
			if user := models.CurrentUser(ctx); user != nil {
				movement.AuthorID = &user.ID
			}
			if err := model.Create(ctx, &movement); err != nil {
				return err
			}
		}
		// Each payment is updated on its own, so a paid one gets its credit note...
		payments, err := model.Query[models.Payment]().WhereEq("sale_id", sale.ID).WhereIn("status", []string{"paid", "pending", "failed"}).Get(ctx)
		if err != nil {
			return err
		}
		for _, payment := range payments {
			status := "cancelled"
			if payment.Status == "paid" {
				status = "refunded"
			}
			if err := model.Update(ctx, &payment, db.Values{"status": status}); err != nil {
				return err
			}
		}
		return model.Update(ctx, &sale, db.Values{"status": "cancelled"})
	})
}

// MoveStock records stock coming in (delivery), going out (loss) or a count correction...
func MoveStock(ctx context.Context, product models.Product, delta int64, reason, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		product, err := model.Query[models.Product]().LockForUpdate().Find(ctx, product.ID)
		if err != nil {
			return err
		}
		if !product.TrackStock {
			return refuse("Le stock de %s n'est pas suivi : active le suivi du stock sur sa fiche", product.Name)
		}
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

// customerName is the name a sale keeps: the member's, or the one the desk typed for a walk-in
// customer...
func customerName(ctx context.Context, userID *int64, typed string) (string, error) {
	if userID == nil {
		name := strings.TrimSpace(typed)
		if name == "" {
			return "", ErrNoCustomer
		}
		return name, nil
	}
	member, err := model.Find[models.User](ctx, *userID)
	if err != nil {
		return "", err
	}
	return member.Name(), nil
}

// saleLabel names the payment of a sale after what was bought, so the payments and the
// accounting export read without opening the sale...
func saleLabel(saleID int64, items []models.SaleItem) string {
	parts := make([]string, 0, len(items))
	for _, item := range items {
		parts = append(parts, fmt.Sprintf("%d× %s", item.Quantity, item.Name))
	}
	label := "Boutique n°" + strconv.FormatInt(saleID, 10) + " · " + strings.Join(parts, ", ")
	if r := []rune(label); len(r) > 250 {
		label = string(r[:249]) + "…"
	}
	return label
}

// AssignSale changes who a sale belongs to, a member or a named walk-in customer, and its payment
// with it...
func AssignSale(ctx context.Context, sale models.Sale, userID *int64, typed string) error {
	if sale.Status == "cancelled" {
		return refuse("Cette vente est annulée")
	}
	name, err := customerName(ctx, userID, typed)
	if err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		payment, err := model.Query[models.Payment]().WhereEq("sale_id", sale.ID).LockForUpdate().First(ctx)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		if err == nil {
			// A sale on a member's tab is owed by that member: it cannot become a walk-in's...
			if userID == nil && payment.Status == "pending" {
				return refuse("Cette vente est à régler sur le compte d'un adhérent : choisis un adhérent")
			}
			if err := model.Update(ctx, &payment, db.Values{"user_id": userID}); err != nil {
				return err
			}
		}
		return model.Update(ctx, &sale, db.Values{"user_id": userID, "customer_name": name})
	})
}
