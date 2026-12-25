package handlers

import (
	"encoding/json"
	"net/http"
)

//http.ResponseWriter is an interface that allows us to write HTTP responses, and *http.Request represents the incoming HTTP request.
//http.Reqest is a struct that contains all the information about the incoming request, such as the URL, headers, and body.
func HealthHandler(w http.ResponseWriter, r *http.Request){
	//map[string]string creates a map with two key-value pairs: "status" and "message". The "status" key has the value "ok", indicating that the API is healthy, and the "message" key has a message indicating that the API is running.
	response := map[string]string{
		"status": "ok",
		"message": "Stationery Inventory API is running",
	}
	//content-type =>Tells the client that the response contains JSON.
	w.Header().Set("Content-Type", "application/json")
	//Converts Go data into JSON and writes it to the response.(json.NewEncoder(w) creates a new JSON encoder that writes to the http.ResponseWriter. The Encode method is then called with the response map, which serializes the map into JSON format and writes it to the response body.
	json.NewEncoder(w).Encode(response)
}
