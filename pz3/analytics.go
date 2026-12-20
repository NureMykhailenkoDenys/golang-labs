package main

import (
	"net/http"
)

// Блок аналізу даних

type RouteStat struct {
	Route   string
	Tickets int
	Revenue float64
}

type LoadStat struct {
	FlightNo string
	Route    string
	Sold     int
	Seats    int
	Percent  float64
}

type MonthStat struct {
	Month   string
	Tickets int
	Revenue float64
}

type TopPassenger struct {
	Name    string
	Tickets int
	Spent   float64
}

type analyticsPage struct {
	Routes     []RouteStat
	Loads      []LoadStat
	Months     []MonthStat
	Passengers []TopPassenger
	Total      float64
	AvgPrice   float64
	Business   int
	Economy    int
}

func AnalyticsHandler(w http.ResponseWriter, r *http.Request) {
	page := analyticsPage{}

	// популярність напрямків
	rows, err := database.Query(`
		SELECT CONCAT(a1.city, ' - ', a2.city) AS route, COUNT(t.id), IFNULL(SUM(t.price), 0)
		FROM flights f
		JOIN airports a1 ON a1.id = f.from_airport
		JOIN airports a2 ON a2.id = f.to_airport
		LEFT JOIN tickets t ON t.flight_id = f.id
		GROUP BY route ORDER BY COUNT(t.id) DESC, route`)
	if err != nil {
		showError(w, err)
		return
	}
	for rows.Next() {
		s := RouteStat{}
		rows.Scan(&s.Route, &s.Tickets, &s.Revenue)
		page.Routes = append(page.Routes, s)
	}
	rows.Close()

	// заповненість рейсів
	rows, err = database.Query(`
		SELECT f.flight_no, CONCAT(a1.code, '-', a2.code), COUNT(t.id), ac.seats
		FROM flights f
		JOIN airports a1 ON a1.id = f.from_airport
		JOIN airports a2 ON a2.id = f.to_airport
		JOIN aircraft ac ON ac.id = f.aircraft_id
		LEFT JOIN tickets t ON t.flight_id = f.id
		GROUP BY f.id, f.flight_no, a1.code, a2.code, ac.seats
		ORDER BY COUNT(t.id) / ac.seats DESC`)
	if err != nil {
		showError(w, err)
		return
	}
	for rows.Next() {
		s := LoadStat{}
		rows.Scan(&s.FlightNo, &s.Route, &s.Sold, &s.Seats)
		s.Percent = float64(s.Sold) * 100 / float64(s.Seats)
		page.Loads = append(page.Loads, s)
	}
	rows.Close()

	// продажі за місяцями
	rows, err = database.Query(`
		SELECT DATE_FORMAT(sold_at, '%m.%Y'), COUNT(*), SUM(price)
		FROM tickets GROUP BY DATE_FORMAT(sold_at, '%m.%Y'), YEAR(sold_at), MONTH(sold_at)
		ORDER BY YEAR(sold_at), MONTH(sold_at)`)
	if err != nil {
		showError(w, err)
		return
	}
	for rows.Next() {
		s := MonthStat{}
		rows.Scan(&s.Month, &s.Tickets, &s.Revenue)
		page.Months = append(page.Months, s)
	}
	rows.Close()

	// найактивніші пасажири
	rows, err = database.Query(`
		SELECT p.full_name, COUNT(t.id), SUM(t.price)
		FROM passengers p JOIN tickets t ON t.passenger_id = p.id
		GROUP BY p.id, p.full_name ORDER BY SUM(t.price) DESC LIMIT 3`)
	if err != nil {
		showError(w, err)
		return
	}
	for rows.Next() {
		s := TopPassenger{}
		rows.Scan(&s.Name, &s.Tickets, &s.Spent)
		page.Passengers = append(page.Passengers, s)
	}
	rows.Close()

	database.QueryRow("SELECT IFNULL(SUM(price), 0), IFNULL(AVG(price), 0) FROM tickets").Scan(&page.Total, &page.AvgPrice)
	database.QueryRow("SELECT COUNT(*) FROM tickets WHERE class = 'бізнес'").Scan(&page.Business)
	database.QueryRow("SELECT COUNT(*) FROM tickets WHERE class = 'економ'").Scan(&page.Economy)

	render(w, "analytics.html", page)
}
