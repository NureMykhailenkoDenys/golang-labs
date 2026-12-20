package main

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"
)

type Airport struct {
	Id      int
	Code    string
	City    string
	Country string
}

type Aircraft struct {
	Id    int
	Model string
	Seats int
}

type Flight struct {
	Id         int
	FlightNo   string
	FromId     int
	ToId       int
	AircraftId int
	From       string
	To         string
	Aircraft   string
	Departure  time.Time
	BasePrice  float64
	Seats      int
	Sold       int
}

const dtLayout = "2006-01-02T15:04" // формат поля datetime-local

func (f Flight) DepartureInput() string { return f.Departure.Format(dtLayout) }
func (f Flight) DepartureText() string  { return f.Departure.Format("02.01.2006 15:04") }

func loadAirports() ([]Airport, error) {
	rows, err := database.Query("SELECT id, code, city, country FROM airports ORDER BY city")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Airport{}
	for rows.Next() {
		a := Airport{}
		if err := rows.Scan(&a.Id, &a.Code, &a.City, &a.Country); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

func loadAircraft() ([]Aircraft, error) {
	rows, err := database.Query("SELECT id, model, seats FROM aircraft ORDER BY model")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Aircraft{}
	for rows.Next() {
		a := Aircraft{}
		if err := rows.Scan(&a.Id, &a.Model, &a.Seats); err != nil {
			return nil, err
		}
		list = append(list, a)
	}
	return list, nil
}

const flightSelect = `
SELECT f.id, f.flight_no, f.from_airport, f.to_airport, f.aircraft_id,
       CONCAT(a1.city, ' (', a1.code, ')'), CONCAT(a2.city, ' (', a2.code, ')'),
       ac.model, f.departure, f.base_price, ac.seats,
       (SELECT COUNT(*) FROM tickets t WHERE t.flight_id = f.id)
FROM flights f
JOIN airports a1 ON a1.id = f.from_airport
JOIN airports a2 ON a2.id = f.to_airport
JOIN aircraft ac ON ac.id = f.aircraft_id`

func scanFlight(sc interface{ Scan(...any) error }) (Flight, error) {
	f := Flight{}
	err := sc.Scan(&f.Id, &f.FlightNo, &f.FromId, &f.ToId, &f.AircraftId, &f.From, &f.To,
		&f.Aircraft, &f.Departure, &f.BasePrice, &f.Seats, &f.Sold)
	return f, err
}

func loadFlights() ([]Flight, error) {
	rows, err := database.Query(flightSelect + " ORDER BY f.departure")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	list := []Flight{}
	for rows.Next() {
		f, err := scanFlight(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, f)
	}
	return list, nil
}

type flightPage struct {
	Flights  []Flight
	Flight   Flight
	Airports []Airport
	Aircraft []Aircraft
}

func FlightsHandler(w http.ResponseWriter, r *http.Request) {
	flights, err := loadFlights()
	if err != nil {
		showError(w, err)
		return
	}
	airports, _ := loadAirports()
	aircraft, _ := loadAircraft()
	render(w, "flights.html", flightPage{Flights: flights, Airports: airports, Aircraft: aircraft})
}

// readFlightForm перевіряє дані форми рейсу
func readFlightForm(r *http.Request) (Flight, string) {
	r.ParseForm()
	f := Flight{FlightNo: r.FormValue("flight_no")}
	f.FromId, _ = strconv.Atoi(r.FormValue("from"))
	f.ToId, _ = strconv.Atoi(r.FormValue("to"))
	f.AircraftId, _ = strconv.Atoi(r.FormValue("aircraft"))
	dep, err := time.Parse(dtLayout, r.FormValue("departure"))
	if err != nil {
		return f, "Некоректна дата вильоту"
	}
	f.Departure = dep
	f.BasePrice, err = strconv.ParseFloat(r.FormValue("price"), 64)
	if err != nil || f.BasePrice <= 0 {
		return f, "Ціна має бути додатним числом"
	}
	if f.FlightNo == "" {
		return f, "Не вказано номер рейсу"
	}
	if f.FromId == f.ToId {
		return f, "Аеропорти вильоту та прибуття мають бути різними"
	}
	return f, ""
}

func CreateFlightHandler(w http.ResponseWriter, r *http.Request) {
	f, msg := readFlightForm(r)
	if msg != "" {
		render(w, "error.html", msg)
		return
	}
	_, err := database.Exec(`INSERT INTO flights (flight_no, from_airport, to_airport, aircraft_id, departure, base_price)
		VALUES (?, ?, ?, ?, ?, ?)`, f.FlightNo, f.FromId, f.ToId, f.AircraftId, f.Departure, f.BasePrice)
	if err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/flights", http.StatusSeeOther)
}

func EditFlightPage(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	f, err := scanFlight(database.QueryRow(flightSelect+" WHERE f.id = ?", id))
	if err != nil {
		showError(w, err)
		return
	}
	airports, _ := loadAirports()
	aircraft, _ := loadAircraft()
	render(w, "flight_edit.html", flightPage{Flight: f, Airports: airports, Aircraft: aircraft})
}

func EditFlightHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	f, msg := readFlightForm(r)
	if msg != "" {
		render(w, "error.html", msg)
		return
	}
	_, err := database.Exec(`UPDATE flights SET flight_no=?, from_airport=?, to_airport=?, aircraft_id=?,
		departure=?, base_price=? WHERE id=?`, f.FlightNo, f.FromId, f.ToId, f.AircraftId, f.Departure, f.BasePrice, id)
	if err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/flights", http.StatusSeeOther)
}

func DeleteFlightHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if _, err := database.Exec("DELETE FROM flights WHERE id = ?", id); err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/flights", http.StatusSeeOther)
}
