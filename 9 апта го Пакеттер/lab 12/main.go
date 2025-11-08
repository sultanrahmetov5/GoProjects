package main

import (
	"fmt"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	r := mux.NewRouter()

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Сәлем! Go сервер жұмыс істеп тұр.")
	})

	fmt.Println("✅ Сервер http://localhost:8080 адресінде жұмыс істеп тұр...")
	http.ListenAndServe(":8080", r)
}
