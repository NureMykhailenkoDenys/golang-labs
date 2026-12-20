package main

import (
	"net/http"
	"strconv"
	"strings"
)

// Довідники: аеропорти та літаки (перегляд і додавання)

type directoryPage struct {
	Airports []Airport
	Aircraft []Aircraft
}

func DirectoryHandler(w http.ResponseWriter, r *http.Request) {
	airports, err := loadAirports()
	if err != nil {
		showError(w, err)
		return
	}
	aircraft, err := loadAircraft()
	if err != nil {
		showError(w, err)
		return
	}
	render(w, "directory.html", directoryPage{airports, aircraft})
}

func CreateAirportHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	code := strings.ToUpper(strings.TrimSpace(r.FormValue("code")))
	city := strings.TrimSpace(r.FormValue("city"))
	country := strings.TrimSpace(r.FormValue("country"))
	if len(code) != 3 || city == "" || country == "" {
		render(w, "error.html", "Код аеропорту має складатися з 3 літер, місто і країна обов'язкові")
		return
	}
	_, err := database.Exec("INSERT INTO airports (code, city, country) VALUES (?, ?, ?)", code, city, country)
	if err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/directory", http.StatusSeeOther)
}

func CreateAircraftHandler(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	model := strings.TrimSpace(r.FormValue("model"))
	seats, err := strconv.Atoi(r.FormValue("seats"))
	if model == "" || err != nil || seats <= 0 {
		render(w, "error.html", "Вкажіть модель і додатну кількість місць")
		return
	}
	if _, err := database.Exec("INSERT INTO aircraft (model, seats) VALUES (?, ?)", model, seats); err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/directory", http.StatusSeeOther)
}
