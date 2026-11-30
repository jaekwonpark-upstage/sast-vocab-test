package main

import (
	"database/sql"
	"net/http"
)

func ssrfHandler(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	resp, _ := http.Get("http://internal/" + url)
	_ = resp
}

func redirectHandler(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("next")
	http.Redirect(w, r, "https://example.com/"+target, http.StatusFound)
}

func idorHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	id := r.FormValue("id")
	row := db.QueryRow("SELECT * FROM users WHERE id = $1", id)
	_ = row
}
