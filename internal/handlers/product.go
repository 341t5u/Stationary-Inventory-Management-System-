package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"stationery-inventory/internal/models"
	"stationery-inventory/internal/store"
)

//This means our ProductHandler has access to the application's store.We can now retrieve products and add new products.

type ProductHandler struct {
	
	Store *store.Store
}
	func (h *ProductHandler) HandleProducts(
		w http.ResponseWriter,
		r *http.Request,
	){
		//- POST /products – Create a product.
        //- GET /products – Retrieve all products.
		if r.Method == http.MethodGet {
			h.ListProducts(w,r)
			return
		}
		if r.Method == http.MethodPost {
			h.CreateProduct(w, r)
			return
		}
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}//create an empty slice of products.,loop through our products map., append every product to the slice.,convert the slice to JSON.,send the JSON to the client.
    func (h *ProductHandler) ListProducts(
		//This method retrieves all products from the store and sends them as a JSON response to the client.
		w http.ResponseWriter,
		//The http.ResponseWriter is used to write the HTTP response, and the *http.Request represents the incoming HTTP request.
	    r *http.Request,
	){
		//This method retrieves all products from the store and sends them as a JSON response to the client.
		products := make([]models.Product,0)
		//We loop through the Products map in the store and append each product to the products slice. This allows us to collect all products into a single slice for JSON encoding.
		for _, product := range h.Store.Products{
			
			products = append(products, product)
		}
	//We set the Content-Type header of the HTTP response to "application/json" to indicate that the response body contains JSON data. This is important for clients to correctly interpret the response.
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)

	}
	
	func (h *ProductHandler) CreateProduct(
		//This method creates a new product based on the JSON data sent in the request body. It decodes the JSON, assigns a unique ID to the product, adds it to the store, and sends a JSON response with the created product.
		w http.ResponseWriter,
		r *http.Request,
	){
		var product models.Product
		
		err := json.NewDecoder(r.Body).Decode(&product)
		
		if err != nil {
			//If there is an error decoding the JSON request body, we send a 400 Bad Request response to the client with an error message indicating that the JSON is invalid.
			http.Error(w,"Invalid JSON", http.StatusBadRequest)
			//We return from the function to prevent further processing of the request since the JSON is invalid.
			return
		}	
		//Assign a unique ID to the new product by using the NextProductID from the store. This ensures that each product has a unique identifier.
		product.ID = h.Store.NextProductID
		//Add the new product to the store's Products map, using the product's ID as the key. This allows us to retrieve the product later using its ID.
		h.Store.Products[product.ID]= product
		//Increment the NextProductID so that the next product created will have a unique ID.
		h.Store.NextProductID++
		//Set the response header to indicate that the response content is JSON, set the HTTP status code to 201 Created, and encode the newly created product as JSON in the response body. This provides feedback to the client that the product was successfully created.
		w.Header().Set("Content-Type", "application/json")
		//Set the HTTP status code to 201 Created, indicating that a new resource has been successfully created.
		w.WriteHeader(http.StatusCreated)
		//Encode the newly created product as JSON and write it to the response body. This allows the client to see the details of the created product, including its assigned ID.
		json.NewEncoder(w).Encode(product)

	}

	func (h *ProductHandler) GetProduct(
		w http.ResponseWriter,
		r *http.Request,
	){
		//Converts a string into an integer.(strconv)  and Retrieves the ID from the URL path.(r.PathValue("id"))
		id, err := strconv.Atoi(r.PathValue("id"))
//If there is an error converting the ID to an integer, we send a 400 Bad Request response to the client with an error message indicating that the product ID is invalid.
		if err != nil {
			http.Error(w, "Invalid product ID", http.StatusBadRequest)
			return
		}
		//We retrieve the product from the store's Products map using the provided ID. The second return value, exists, indicates whether the product was found in the map.
		product, exists := h.Store.Products[id]
//If the product does not exist in the store, we send a 404 Not Found response to the client with an error message indicating that the product was not found.
		if !exists {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
//If the product exists, we set the Content-Type header to "application/json" and encode the product as JSON in the response body. This allows the client to receive the details of the requested product.
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(product)

	}

	func (h *ProductHandler) UpdateProduct(
		//This method updates an existing product based on the ID provided in the URL path and the JSON data sent in the request body. It checks if the product exists, decodes the updated product data, and updates the store accordingly.
		w http.ResponseWriter,
		//This parameter represents the HTTP request object, which contains information about the incoming request, including the request body.
		r *http.Request,
	){
		id, err := strconv.Atoi(r.PathValue("id"))

		if err != nil {
			http.Error(w, "Invalid product ID", http.StatusBadRequest)
			return
		}
//We check if the product with the specified ID exists in the store's Products map. If it does not exist, we send a 404 Not Found response to the client with an error message indicating that the product was not found.
		_, exists := h.Store.Products[id]

		if !exists {
			http.Error(w, "Product not found", http.StatusNotFound)
			return
		}
//We declare a variable updatedProduct of type models.Product to hold the updated product data that will be sent in the request body. This variable will be used to decode the JSON data from the request.
		var updatedProduct models.Product
		err = json.NewDecoder(r.Body).Decode(&updatedProduct)

		if err != nil{
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		updatedProduct.ID = id
		h.Store.Products[id] = updatedProduct

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(updatedProduct)
	}
