package main

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

var database *sql.DB

// render підключає загальний шаблон layout.html і шаблон сторінки
func render(w http.ResponseWriter, page string, data any) {
	tmpl, err := template.ParseFiles("templates/layout.html", "templates/"+page)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := tmpl.ExecuteTemplate(w, "layout", data); err != nil {
		log.Println(err)
	}
}

func showError(w http.ResponseWriter, err error) {
	log.Println(err)
	render(w, "error.html", err.Error())
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	var stats struct{ Flights, Passengers, Tickets int }
	database.QueryRow("SELECT COUNT(*) FROM flights").Scan(&stats.Flights)
	database.QueryRow("SELECT COUNT(*) FROM passengers").Scan(&stats.Passengers)
	database.QueryRow("SELECT COUNT(*) FROM tickets").Scan(&stats.Tickets)
	render(w, "index.html", stats)
}

func main() {
	dsn := os.Getenv("AIRLINE_DSN")
	if dsn == "" {
		dsn = "root:root@tcp(127.0.0.1:3306)/airline?parseTime=true"
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	if err = db.Ping(); err != nil {
		log.Fatal("немає з'єднання з MySQL: ", err)
	}
	database = db
	defer db.Close()

	router := mux.NewRouter()
	router.HandleFunc("/", IndexHandler)

	router.HandleFunc("/flights", FlightsHandler)
	router.HandleFunc("/flights/create", CreateFlightHandler).Methods("POST")
	router.HandleFunc("/flights/edit/{id:[0-9]+}", EditFlightPage).Methods("GET")
	router.HandleFunc("/flights/edit/{id:[0-9]+}", EditFlightHandler).Methods("POST")
	router.HandleFunc("/flights/delete/{id:[0-9]+}", DeleteFlightHandler).Methods("POST")

	router.HandleFunc("/passengers", PassengersHandler)
	router.HandleFunc("/passengers/create", CreatePassengerHandler).Methods("POST")
	router.HandleFunc("/passengers/edit/{id:[0-9]+}", EditPassengerPage).Methods("GET")
	router.HandleFunc("/passengers/edit/{id:[0-9]+}", EditPassengerHandler).Methods("POST")
	router.HandleFunc("/passengers/delete/{id:[0-9]+}", DeletePassengerHandler).Methods("POST")

	router.HandleFunc("/tickets", TicketsHandler)
	router.HandleFunc("/tickets/create", CreateTicketHandler).Methods("POST")
	router.HandleFunc("/tickets/edit/{id:[0-9]+}", EditTicketPage).Methods("GET")
	router.HandleFunc("/tickets/edit/{id:[0-9]+}", EditTicketHandler).Methods("POST")
	router.HandleFunc("/tickets/delete/{id:[0-9]+}", DeleteTicketHandler).Methods("POST")

	router.HandleFunc("/directory", DirectoryHandler)
	router.HandleFunc("/airports/create", CreateAirportHandler).Methods("POST")
	router.HandleFunc("/aircraft/create", CreateAircraftHandler).Methods("POST")

	router.HandleFunc("/analytics", AnalyticsHandler)

	router.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("Сервер запущено: http://localhost:8181")
	log.Fatal(http.ListenAndServe(":8181", router))
}
