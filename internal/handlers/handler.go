package handlers

import (
	"BookLibrary/internal/database"
	"encoding/json"
	"fmt"
	"net/http"
)

func GetBookRequest(w http.ResponseWriter, r *http.Request){
	
	w.Header().Set("Content-Type", "application/json")
	err := json.NewEncoder(w).Encode(database.Database)          
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func PostBookRequest(w http.ResponseWriter, r *http.Request){
	decoder := json.NewDecoder(r.Body)

	var finalJson database.Book
	err := decoder.Decode(&finalJson)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	

	database.Database = append(database.Database, finalJson)

	fmt.Fprintf(w, "Posted Title: %s, Author: %s\n", finalJson.Title, finalJson.Author)
}


func GetBookByIdRequest(w http.ResponseWriter, r *http.Request){

	w.Header().Set("Content-Type", "application/json")

	id := r.PathValue("id")


	for _, book := range database.Database {
		if book.BookIdentifier == id {
			err := json.NewEncoder(w).Encode(book)          
			if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
	}
	http.Error(w, "No book with "+ id +" found.", 404)
}


func PutBookRequest(w http.ResponseWriter, r *http.Request){
	w.Header().Set("Content-Type", "application/json")
	decoder := json.NewDecoder(r.Body)


	id := r.PathValue("id")

	var finalJson database.Book
	err := decoder.Decode(&finalJson)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	for i, book := range database.Database {
		if book.BookIdentifier == id {
			database.Database[i].Title = finalJson.Title
			database.Database[i].Author = finalJson.Author
			err := json.NewEncoder(w).Encode(database.Database[i])          
			if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
	}	
	http.Error(w, "No book with "+ id +" found.", 404)
}
