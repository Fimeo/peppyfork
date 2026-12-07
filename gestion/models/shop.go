package models

import "time"

type Product struct {
	ID                int64      `json:"id"`
	Name              string     `json:"name"`
	Category          string     `json:"category" db:",default"`
	SKU               string     `json:"sku" db:"sku,default"`
	PriceCents        int64      `json:"price_cents" db:",default"`
	CostCents         int64      `json:"cost_cents" db:",default"`
	Stock             int64      `json:"stock" db:",default"`
	LowStockThreshold int64      `json:"low_stock_threshold"`
	Active            bool       `json:"active"`
	TrackStock        bool       `json:"track_stock"`
	ArchivedAt        *time.Time `json:"archived_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`
}

func (p Product) AuditLabel() string { return p.Name }

func (p Product) IsLow() bool { return p.TrackStock && p.Stock <= p.LowStockThreshold }

type Sale struct {
	ID            int64     `json:"id"`
	UserID        *int64    `json:"user_id"`
	CustomerName  string    `json:"customer_name" db:",default"`
	TotalCents    int64     `json:"total_cents"`
	PaymentMethod string    `json:"payment_method" db:",default"`
	Status        string    `json:"status" db:",default"`
	Note          string    `json:"note" db:",default"`
	SellerID      *int64    `json:"seller_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Items   []SaleItem `json:"items,omitzero" model:"has_many"`
	Payment *Payment   `json:"payment,omitzero" model:"has_one"`
	User    *User      `json:"user,omitzero" model:"belongs_to"`
	Seller  *User      `json:"seller,omitzero" model:"belongs_to,foreign_key=seller_id"`
}

func (s Sale) AuditLabel() string { return "Vente" }

type SaleItem struct {
	ID             int64  `json:"id"`
	SaleID         int64  `json:"sale_id"`
	ProductID      int64  `json:"product_id"`
	Name           string `json:"name"`
	Quantity       int64  `json:"quantity"`
	UnitPriceCents int64  `json:"unit_price_cents"`
	UnitCostCents  int64  `json:"unit_cost_cents" db:",default"`
}

type StockMovement struct {
	ID        int64     `json:"id"`
	ProductID int64     `json:"product_id"`
	Delta     int64     `json:"delta"`
	Reason    string    `json:"reason"`
	SaleID    *int64    `json:"sale_id"`
	Note      string    `json:"note" db:",default"`
	AuthorID  *int64    `json:"author_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Product *Product `json:"product,omitzero" model:"belongs_to"`
	Author  *User    `json:"author,omitzero" model:"belongs_to,foreign_key=author_id"`
}
