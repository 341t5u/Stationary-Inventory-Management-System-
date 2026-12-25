package main

import (
	"fmt"
	"log"
	"net/http"
	"stationery-inventory/internal/handlers"
	"stationery-inventory/internal/store"
)
func main() {
	//FOR TESTING PURPOSES ONLY
	// fmt.Println("Starting Stationery Inventory API...")
	// err:= http.ListenAndServe(":8080",nil)
	// if err != nil{
	// 	log.Fatal(err)
	// }
	//
//We create a new instance of the Store struct by calling the NewStore function. This initializes the store with empty maps for products and sales, as well as setting the next product and sale IDs to 1.
	appStore := store.NewStore()
//We create a new instance of the ProductHandler struct and assign the appStore to its Store field. This allows the ProductHandler to access the application's store for managing products.
	productHandler := &handlers.ProductHandler{
		Store: appStore,
	}
//We create a new instance of the InventoryHandler struct and assign the appStore to its Store field. This allows the InventoryHandler to access the application's store for managing inventory adjustments.
	inventoryHandler := &handlers.InventoryHandler{
		Store: appStore,
	}
	saleHandler := &handlers.SaleHandler{
    Store: appStore,
}
	//We create a new HTTP request multiplexer (ServeMux) using http.NewServeMux(). The ServeMux allows us to register multiple HTTP handlers for different routes.
	mux := http.NewServeMux()
//We register the HealthHandler function to handle requests to the "/health" endpoint. When a request is made to this endpoint, the HealthHandler will be invoked to respond with the health status of the API.
	mux.HandleFunc("/health", handlers.HealthHandler)
	//We register the HandleProducts method of the ProductHandler to handle requests to the "/products" endpoint. This method will handle both GET and POST requests for managing products.
	mux.HandleFunc("/products", productHandler.HandleProducts)
	//We register the GetProduct method of the ProductHandler to handle GET requests to the "/products/{id}" endpoint. This allows clients to retrieve a specific product by its ID.
	mux.HandleFunc("GET /products/{id}", productHandler.GetProduct)
	//We register the UpdateProduct method of the ProductHandler to handle PUT requests to the "/products/{id}" endpoint. This allows clients to update a specific product by its ID.
	mux.HandleFunc("PUT /products/{id}", productHandler.UpdateProduct)
	mux.HandleFunc("POST /inventory/adjustments", inventoryHandler.AdjustStock)
	mux.HandleFunc("GET /inventory/low-stock", inventoryHandler.LowStock)
	mux.HandleFunc("POST /sales",saleHandler.CreateSale,)


	//We print a message to the console indicating that the server is running and listening on http://localhost:8080. This is useful for developers to know where to access the API.
	fmt.Println("Server running on http://localhost:8080")
	
	err := http.ListenAndServe(":8080",mux)

	if err != nil{
		log.Fatal(err)

	}
	
}
