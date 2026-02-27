package main

import (
	"html/template"
	"log"
	"net/http"

	"github.com/isundeep0/go-auth-system/config"
	"github.com/isundeep0/go-auth-system/db"
	"github.com/isundeep0/go-auth-system/handlers"
	"github.com/isundeep0/go-auth-system/routes"
)

func main() {

	config.LoadConfig()

	databaseURL := buildDatabaseURL()
	db.InitDB(databaseURL)
	defer db.CloseDB()

	loginTmpl := template.Must(template.ParseFiles("templates/index.html"))
	registerTmpl := template.Must(template.ParseFiles("templates/register.html"))

	handlers.InitTemplates(loginTmpl, registerTmpl)

	routes.SetupRoutes()

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func buildDatabaseURL() string {
	return "postgres://" +
		config.DBUser + ":" +
		config.DBPassword + "@" +
		config.DBHost + ":" +
		config.DBPort + "/" +
		config.DBName +
		"?sslmode=" + config.DBSSLMode
}
