package main

import (
	"awesomeProject/internal/cache"
	"awesomeProject/internal/handler"
	"awesomeProject/internal/service"
	"awesomeProject/internal/store"
	"log"
	"net/http"
)

// TIP <p>To run your code, right-click the code and select <b>Run</b>.</p> <p>Alternatively, click
// the <icon src="AllIcons.Actions.Execute"/> icon in the gutter and select the <b>Run</b> menu item from here.</p>
func main() {
	c := cache.New()
	st := store.NewMemoryStore()
	svc := service.New(st, c)
	h := handler.New(svc)
	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", h.Shorten)
	mux.HandleFunc("/shorten/", h.Redirect)
	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
