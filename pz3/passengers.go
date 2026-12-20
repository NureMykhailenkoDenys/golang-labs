package main

import (
	"net/http"
	"strings"

	"github.com/gorilla/mux"
)

type Passenger struct {
	Id       int
	FullName string
	Passport string
	Phone    string
	Tickets  int
}

func loadPassengers() ([]Passenger, error) {
	rows, err := database.Query(`SELECT p.id, p.full_name, p.passport, IFNULL(p.phone, ''),
		(SELECT COUNT(*) FROM tickets t WHERE t.passenger_id = p.id)
		FROM passengers p ORDER BY p.full_name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Passenger{}
	for rows.Next() {
		p := Passenger{}
		if err := rows.Scan(&p.Id, &p.FullName, &p.Passport, &p.Phone, &p.Tickets); err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func PassengersHandler(w http.ResponseWriter, r *http.Request) {
	list, err := loadPassengers()
	if err != nil {
		showError(w, err)
		return
	}
	render(w, "passengers.html", list)
}

func readPassengerForm(r *http.Request) (Passenger, string) {
	r.ParseForm()
	p := Passenger{
		FullName: strings.TrimSpace(r.FormValue("full_name")),
		Passport: strings.ToUpper(strings.TrimSpace(r.FormValue("passport"))),
		Phone:    strings.TrimSpace(r.FormValue("phone")),
	}
	if p.FullName == "" || p.Passport == "" {
		return p, "ПІБ та номер паспорта обов'язкові"
	}
	return p, ""
}

func CreatePassengerHandler(w http.ResponseWriter, r *http.Request) {
	p, msg := readPassengerForm(r)
	if msg != "" {
		render(w, "error.html", msg)
		return
	}
	_, err := database.Exec("INSERT INTO passengers (full_name, passport, phone) VALUES (?, ?, ?)",
		p.FullName, p.Passport, p.Phone)
	if err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/passengers", http.StatusSeeOther)
}

func EditPassengerPage(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p := Passenger{}
	err := database.QueryRow("SELECT id, full_name, passport, IFNULL(phone, '') FROM passengers WHERE id = ?", id).
		Scan(&p.Id, &p.FullName, &p.Passport, &p.Phone)
	if err != nil {
		showError(w, err)
		return
	}
	render(w, "passenger_edit.html", p)
}

func EditPassengerHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	p, msg := readPassengerForm(r)
	if msg != "" {
		render(w, "error.html", msg)
		return
	}
	_, err := database.Exec("UPDATE passengers SET full_name=?, passport=?, phone=? WHERE id=?",
		p.FullName, p.Passport, p.Phone, id)
	if err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/passengers", http.StatusSeeOther)
}

func DeletePassengerHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if _, err := database.Exec("DELETE FROM passengers WHERE id = ?", id); err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/passengers", http.StatusSeeOther)
}
