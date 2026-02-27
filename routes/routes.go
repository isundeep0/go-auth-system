package routes

import (
	"net/http"

	"github.com/isundeep0/go-auth-system/handlers"
)

func SetupRoutes() {

	fs := http.FileServer(http.Dir("static"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))

	http.HandleFunc("/", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
}
