// It groups all the information our application needs to manage.products and sales
package store

import "stationery-inventory/internal/models"

type Store struct{
	Products map[int]models.Product
	Sales map[int]models.Sale
	Adjustments []models.InventoryAdjustment
	NextAdjustmentID int
	NextProductID int
	NextSaleID int

}
//It is a function that creates and initializes a new store.
func NewStore() *Store {
	return &Store{
		//It initializes a map so we can safely add values to it and ID
		Products: make(map[int]models.Product),
		Sales: make(map[int]models.Sale),
		Adjustments: make([]models.InventoryAdjustment, 0),
		NextAdjustmentID: 1,
		NextProductID: 1,
		NextSaleID: 1,

	}
}






