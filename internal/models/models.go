package models

import "time"

type Product struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Category string `json:"category"`
	PriceCents int64 `json:"price_cents"`
	StockQuantity int `json:"stock_quantity"`
	LowStockThreshold int `json:"low_stock_threshold"`

}
type Sale struct {
	ID int `json:"id"`
	Items []SaleItem `json:"items"`
	TotalCents int64 `json:"total_cents"`
	CreatedAt time.Time `json:"created_at"`
}
type SaleItem struct{
	ProductID int `json:"product_id"`
	Quantity int `json:"quantity"`
	UnitPrice int64 `json:"unit_price"`
	SubTotal int64`json:"sub_total"`

}	

type InventoryAdjustment struct {
	ID int `json:"id"`
	ProductID int `json:"product_id"`
	QuantityChange int `json:"quantity-change"`
	Reason string `json:"reason"`
	CreatedAt time.Time `json:"created_at"`
}
