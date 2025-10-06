package main

import (
	"BookLibrary/internal/handlers"
	"fmt"
	"net/http"
)



func main(){
	http.HandleFunc("/GetBooks", handlers.GetBookRequest)
	http.HandleFunc("/AddBook", handlers.PostBookRequest)
	http.HandleFunc("/GetBooks/{id}", handlers.GetBookByIdRequest)
	http.HandleFunc("/PutBook/{id}", handlers.PutBookRequest)
	err := http.ListenAndServe(":3333", nil)
	fmt.Print(err)
}