// package handlers

// import (
// 	"encoding/json"
// 	"net/http"
// 	"time"

// 	"stationery-inventory/internal/models"
// 	"stationery-inventory/internal/store"
// )
// type SaleHandler struct {
// 	Store *store.Store
// }

// func (h *SaleHandler) CreateSale(
// 	w http.ResponseWriter,
// 	r *http.Request,
// ){
// 	var request struct{
// 		Items[]struct{
// 			ProductID int `json:"product_id"`
// 			Quantity int `json:"quantity"`
// 		}`json:"items"`
// 	}
// 	//We receive the products and quantities requested by the customer.
// 	err := json.NewDecoder(r.Body).Decode(&request)

// 	if err!= nil{
// 	http.Error(w, "Invalid JSON", http.StatusBadRequest)
// 	return
//     }

// 	if len(request.Items) == 0 {
// 		http.Error(w, "Sales must contain atleast one Item", http.StatusBadRequest)
// 		return
// 	}
// 	saleItems := make([]models.SaleItem,0)
// 	var totalCents int64
// 	// for _, item := range request.Items {
// 	// 	if item.Quantity <= 0{
// 	// 		http.Error(w, "Quantity must be positive",http.StatusBadRequest)
// 	// 		return
// 	// 	}
//     requested := make(map[int]int)

//         for _, item := range request.Items {

//         if item.Quantity <= 0 {
//             http.Error(w, "Quantity must be positive", http.StatusBadRequest)
//             return
//         }

//         requested[item.ProductID] += item.Quantity

// 		product, exists := h.Store.Products[item.ProductID]

// 		if !exists {
// 			http.Error(w, "Product not found", http.StatusNotFound)
// 			return
// 		}

// 		if product.StockQuantity < requested[item.ProductID] {
// 			http.Error(w, "Insufficient stock", http.StatusConflict)
// 			return
// 		}
// 		subtotal := product.PriceCents * int64(item.Quantity)
// 		saleItem := models.SaleItem{
// 			ProductID: item.ProductID,
// 			Quantity: item.Quantity,
// 			UnitPrice: product.PriceCents,
// 			SubTotal: subtotal,
// 		}
// 		saleItems = append(saleItems, saleItem)
// 		//This adds every item's subtotal.
// 		totalCents += subtotal
// 	}
// 	for _, item := range saleItems {
// 		product := h.Store.Products[item.ProductID]
// 		//This automatically updates the stock after the sale has passed validation.
// 		product.StockQuantity -= item.Quantity
// 		h.Store.Products[item.ProductID] = product
// 	}

// 	sale := models.Sale{
// 		ID: h.Store.NextSaleID,
// 		Items: saleItems,
// 		TotalCents: totalCents,
// 		CreatedAt: time.Now(),
// 	}
// 	h.Store.Sales[sale.ID]=sale
// 	h.Store.NextSaleID++
// 	w.Header().Set("Content-Type", "application/json")
// 	w.WriteHeader(http.StatusCreated)
// 	json.NewEncoder(w).Encode(sale)

// }

package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"stationery-inventory/internal/models"
	"stationery-inventory/internal/store"
)

type SaleHandler struct {
	Store *store.Store
}

func (h *SaleHandler) CreateSale(
	w http.ResponseWriter,
	r *http.Request,
) {
	// 1. Define the incoming request structure.
	var request struct {
		Items []struct {
			ProductID int `json:"product_id"`
			Quantity  int `json:"quantity"`
		} `json:"items"`
	}

	// 2. Decode JSON request.
	err := json.NewDecoder(r.Body).Decode(&request)

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// 3. Check that the sale contains items.
	if len(request.Items) == 0 {
		http.Error(
			w,
			"Sale must contain at least one item",
			http.StatusBadRequest,
		)
		return
	}

	// 4. Count the total requested quantity
	// for each product.
	requested := make(map[int]int)

	for _, item := range request.Items {

		if item.Quantity <= 0 {
			http.Error(
				w,
				"Quantity must be positive",
				http.StatusBadRequest,
			)
			return
		}

		requested[item.ProductID] += item.Quantity
	}

	// 5. Validate that every product exists
	// and has sufficient stock.
	for productID, quantity := range requested {

		product, exists := h.Store.Products[productID]

		if !exists {
			http.Error(
				w,
				"Product not found",
				http.StatusNotFound,
			)
			return
		}

		if product.StockQuantity < quantity {
			http.Error(
				w,
				"Insufficient stock",
				http.StatusConflict,
			)
			return
		}
	}

	// 6. Prepare sale items and calculate total.
	saleItems := make([]models.SaleItem, 0)

	var totalCents int64

	for _, item := range request.Items {

		product := h.Store.Products[item.ProductID]

		subtotal := product.PriceCents * int64(item.Quantity)

		saleItem := models.SaleItem{
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			UnitPrice: product.PriceCents,
			SubTotal:  subtotal,
		}

		saleItems = append(saleItems, saleItem)

		totalCents += subtotal
	}

	// 7. All validations passed.
	// Now reduce inventory.
	for productID, quantity := range requested {

		product := h.Store.Products[productID]

		product.StockQuantity -= quantity

		h.Store.Products[productID] = product
	}

	// 8. Create the sale record.
	sale := models.Sale{
		ID:         h.Store.NextSaleID,
		Items:      saleItems,
		TotalCents: totalCents,
		CreatedAt:  time.Now(),
	}

	// 9. Save the sale.
	h.Store.Sales[sale.ID] = sale

	h.Store.NextSaleID++

	// 10. Return successful JSON response.
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	json.NewEncoder(w).Encode(sale)
}






