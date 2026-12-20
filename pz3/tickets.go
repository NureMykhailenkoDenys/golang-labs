package main

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gorilla/mux"
)

type Ticket struct {
	Id          int
	FlightId    int
	PassengerId int
	Flight      string
	Passenger   string
	Seat        string
	Class       string
	Price       float64
	SoldAt      time.Time
}

func (t Ticket) SoldText() string  { return t.SoldAt.Format("02.01.2006") }
func (t Ticket) SoldInput() string { return t.SoldAt.Format("2006-01-02") }

const ticketSelect = `
SELECT t.id, t.flight_id, t.passenger_id,
       CONCAT(f.flight_no, ' ', a1.code, '-', a2.code), p.full_name,
       t.seat, t.class, t.price, t.sold_at
FROM tickets t
JOIN flights f    ON f.id = t.flight_id
JOIN airports a1  ON a1.id = f.from_airport
JOIN airports a2  ON a2.id = f.to_airport
JOIN passengers p ON p.id = t.passenger_id`

func scanTicket(sc interface{ Scan(...any) error }) (Ticket, error) {
	t := Ticket{}
	err := sc.Scan(&t.Id, &t.FlightId, &t.PassengerId, &t.Flight, &t.Passenger,
		&t.Seat, &t.Class, &t.Price, &t.SoldAt)
	return t, err
}

type ticketPage struct {
	Tickets    []Ticket
	Ticket     Ticket
	Flights    []Flight
	Passengers []Passenger
	Today      string
}

func TicketsHandler(w http.ResponseWriter, r *http.Request) {
	rows, err := database.Query(ticketSelect + " ORDER BY t.sold_at DESC, t.id DESC")
	if err != nil {
		showError(w, err)
		return
	}
	defer rows.Close()
	page := ticketPage{Today: time.Now().Format("2006-01-02")}
	for rows.Next() {
		t, err := scanTicket(rows)
		if err != nil {
			showError(w, err)
			return
		}
		page.Tickets = append(page.Tickets, t)
	}
	page.Flights, _ = loadFlights()
	page.Passengers, _ = loadPassengers()
	render(w, "tickets.html", page)
}

// ціна квитка: базова ціна рейсу, для бізнес-класу - подвійна
func ticketPrice(flightId int, class string) (float64, error) {
	var base float64
	err := database.QueryRow("SELECT base_price FROM flights WHERE id = ?", flightId).Scan(&base)
	if class == "бізнес" {
		base *= 2
	}
	return base, err
}

func readTicketForm(r *http.Request) (Ticket, string) {
	r.ParseForm()
	t := Ticket{
		Seat:  strings.ToUpper(strings.TrimSpace(r.FormValue("seat"))),
		Class: r.FormValue("class"),
	}
	t.FlightId, _ = strconv.Atoi(r.FormValue("flight"))
	t.PassengerId, _ = strconv.Atoi(r.FormValue("passenger"))
	sold, err := time.Parse("2006-01-02", r.FormValue("sold_at"))
	if err != nil {
		return t, "Некоректна дата продажу"
	}
	t.SoldAt = sold
	if t.Seat == "" {
		return t, "Не вказано місце"
	}
	if t.Class != "економ" && t.Class != "бізнес" {
		return t, "Невідомий клас обслуговування"
	}
	return t, ""
}

// freeSeats повертає кількість вільних місць на рейсі
func freeSeats(flightId int) int {
	var seats, sold int
	database.QueryRow(`SELECT ac.seats, (SELECT COUNT(*) FROM tickets WHERE flight_id = f.id)
		FROM flights f JOIN aircraft ac ON ac.id = f.aircraft_id WHERE f.id = ?`, flightId).Scan(&seats, &sold)
	return seats - sold
}

func CreateTicketHandler(w http.ResponseWriter, r *http.Request) {
	t, msg := readTicketForm(r)
	if msg != "" {
		render(w, "error.html", msg)
		return
	}
	if freeSeats(t.FlightId) <= 0 {
		render(w, "error.html", "На цьому рейсі немає вільних місць")
		return
	}
	price, err := ticketPrice(t.FlightId, t.Class)
	if err != nil {
		showError(w, err)
		return
	}
	_, err = database.Exec(`INSERT INTO tickets (flight_id, passenger_id, seat, class, price, sold_at)
		VALUES (?, ?, ?, ?, ?, ?)`, t.FlightId, t.PassengerId, t.Seat, t.Class, price, t.SoldAt)
	if err != nil {
		if strings.Contains(err.Error(), "Duplicate") {
			render(w, "error.html", "Місце "+t.Seat+" на цьому рейсі вже продано")
			return
		}
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/tickets", http.StatusSeeOther)
}

func EditTicketPage(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	t, err := scanTicket(database.QueryRow(ticketSelect+" WHERE t.id = ?", id))
	if err != nil {
		showError(w, err)
		return
	}
	page := ticketPage{Ticket: t}
	page.Flights, _ = loadFlights()
	page.Passengers, _ = loadPassengers()
	render(w, "ticket_edit.html", page)
}

func EditTicketHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	t, msg := readTicketForm(r)
	if msg != "" {
		render(w, "error.html", msg)
		return
	}
	price, err := ticketPrice(t.FlightId, t.Class)
	if err != nil {
		showError(w, err)
		return
	}
	_, err = database.Exec(`UPDATE tickets SET flight_id=?, passenger_id=?, seat=?, class=?, price=?, sold_at=?
		WHERE id=?`, t.FlightId, t.PassengerId, t.Seat, t.Class, price, t.SoldAt, id)
	if err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/tickets", http.StatusSeeOther)
}

func DeleteTicketHandler(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	if _, err := database.Exec("DELETE FROM tickets WHERE id = ?", id); err != nil {
		showError(w, err)
		return
	}
	http.Redirect(w, r, "/tickets", http.StatusSeeOther)
}
