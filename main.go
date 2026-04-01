package main

import (
	"log"
	"net/http"
)

func main() {
	units, err := LoadUnits("./static/units.json")
	if err != nil {
		log.Fatal(err)
	}

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "static/index.html")
	})
	http.HandleFunc("/calculate", func(w http.ResponseWriter, r *http.Request) {
		CalculateHandler(w, r, units)
	})

	log.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
