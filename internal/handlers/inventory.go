package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"stationery-inventory/internal/models"
	"stationery-inventory/internal/store"
)

type InventoryHandler struct {
	Store *store.Store
}
// AdjustStock handles inventory adjustments for products. It updates the stock quantity of a product based on the provided quantity change and records the adjustment in the store.
func (h *InventoryHandler) AdjustStock(
    w http.ResponseWriter,
    r *http.Request,
) {
    var request struct {
        ProductID      int    `json:"product_id"`
        QuantityChange int    `json:"quantity_change"`
        Reason         string `json:"reason"`
    }

    err := json.NewDecoder(r.Body).Decode(&request)

    if err != nil {
        http.Error(w, "Invalid JSON", http.StatusBadRequest)
        return
    }

    product, exists := h.Store.Products[request.ProductID]

    if !exists {
        http.Error(w, "Product not found", http.StatusNotFound)
        return
    }

    if request.QuantityChange == 0 {
        http.Error(w, "Quantity change cannot be zero", http.StatusBadRequest)
        return
    }
//We calculate the new stock quantity by adding the QuantityChange from the request to the current StockQuantity of the product. If the new quantity is negative, we return an error indicating insufficient stock.
    newQuantity := product.StockQuantity + request.QuantityChange
//If the new stock quantity is negative, we send a 409 Conflict response to the client with an error message indicating that there is insufficient stock to fulfill the adjustment request.(This prevents stock from becoming negative.)
    if newQuantity < 0 {
        http.Error(w, "Insufficient stock", http.StatusConflict)
        return
    }
//We update the stock quantity of the product in the store's Products map with the new quantity after applying the adjustment.
    product.StockQuantity = newQuantity

    h.Store.Products[request.ProductID] = product

    adjustment := models.InventoryAdjustment{
        ID:             h.Store.NextAdjustmentID,
        ProductID:      request.ProductID,
        QuantityChange: request.QuantityChange,
        Reason:         request.Reason,
        CreatedAt:      time.Now(),
    }
//We append the newly created adjustment to the store's Adjustments slice, increment the NextAdjustmentID for future adjustments, set the Content-Type header to "application/json", and send a 201 Created response with the adjustment details in JSON format.
    h.Store.Adjustments = append(
        h.Store.Adjustments,
        adjustment,
    )

    h.Store.NextAdjustmentID++

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)

    json.NewEncoder(w).Encode(adjustment)
}
func (h *InventoryHandler) LowStock(
	w http.ResponseWriter,
	r *http.Request,
){
	//create an empty slice:
	products := make([]models.Product, 0)
	// loop through all available products:
	for _, product := range h.Store.Products{
		if product.StockQuantity <= product.LowStockThreshold {
			products = append(products, product)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(products)
}



