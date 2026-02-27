package handlers

import (
	"html/template"
	"net/http"

	"github.com/isundeep0/go-auth-system/db"
)

var (
	loginTmpl    *template.Template
	registerTmpl *template.Template
)

func InitTemplates(login, register *template.Template) {
	loginTmpl = login
	registerTmpl = register
}

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	data := struct {
		Success bool
	}{
		Success: r.URL.Query().Get("success") == "1",
	}

	loginTmpl.Execute(w, data)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		registerTmpl.Execute(w, nil)
		return
	}
	if r.Method == http.MethodPost {
		username := r.FormValue("email")
		password := r.FormValue("password")
		err := db.CreateUser(username, password)
		if err != nil {
			http.Error(w, "User already exists or DB error", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/?success=1", http.StatusSeeOther)
	}
}
