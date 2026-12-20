package main

import (
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
)

var (
	store *Store
	carts = NewCarts()
	pages = map[string]*template.Template{}
)

var funcs = template.FuncMap{
	"money": func(v float64) string { return strconv.FormatFloat(v, 'f', 2, 64) + " грн" },
	"date":  func(t time.Time) string { return t.Format("02.01.2006 15:04") },
}

func loadTemplates() {
	for _, name := range []string{"catalog", "cart", "checkout", "success", "admin", "orders", "message"} {
		pages[name] = template.Must(template.New("").Funcs(funcs).
			ParseFiles("templates/base.html", "templates/"+name+".html"))
	}
}

// view - дані, спільні для всіх сторінок
type view struct {
	CartCount int
	Data      any
}

func render(w http.ResponseWriter, r *http.Request, name string, data any) {
	sid := sessionID(w, r)
	err := pages[name].ExecuteTemplate(w, "base", view{CartCount: carts.Count(sid), Data: data})
	if err != nil {
		log.Println(err)
	}
}

func message(w http.ResponseWriter, r *http.Request, text string) {
	sessionID(w, r) // cookie треба встановити до WriteHeader
	w.WriteHeader(http.StatusBadRequest)
	render(w, r, "message", text)
}

// ---------- каталог ----------

type catalogData struct {
	Products   []Product
	Categories []string
	Current    string
}

func catalogHandler(w http.ResponseWriter, r *http.Request) {
	cat := r.URL.Query().Get("category")
	render(w, r, "catalog", catalogData{store.List(cat), store.Categories(), cat})
}

// ---------- кошик ----------

type cartLine struct {
	Product Product
	Qty     int
	Sum     float64
}

type cartData struct {
	Lines []cartLine
	Total float64
}

func makeCart(sid string) cartData {
	var d cartData
	for id, qty := range carts.Get(sid) {
		p, ok := store.Get(id)
		if !ok {
			carts.Set(sid, id, 0) // товар видалено з магазину
			continue
		}
		line := cartLine{p, qty, p.Price * float64(qty)}
		d.Lines = append(d.Lines, line)
		d.Total += line.Sum
	}
	// стабільний порядок рядків кошика
	for i := 1; i < len(d.Lines); i++ {
		for j := i; j > 0 && d.Lines[j].Product.ID < d.Lines[j-1].Product.ID; j-- {
			d.Lines[j], d.Lines[j-1] = d.Lines[j-1], d.Lines[j]
		}
	}
	return d
}

func cartHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "cart", makeCart(sessionID(w, r)))
}

func cartAddHandler(w http.ResponseWriter, r *http.Request) {
	sid := sessionID(w, r)
	id, _ := strconv.Atoi(r.FormValue("id"))
	p, ok := store.Get(id)
	if !ok {
		message(w, r, "Товар не знайдено")
		return
	}
	if carts.Get(sid)[id]+1 > p.Stock {
		message(w, r, "На складі немає більше одиниць товару «"+p.Name+"»")
		return
	}
	carts.Add(sid, id, 1)
	http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
}

func cartUpdateHandler(w http.ResponseWriter, r *http.Request) {
	sid := sessionID(w, r)
	id, _ := strconv.Atoi(r.FormValue("id"))
	qty, err := strconv.Atoi(r.FormValue("qty"))
	if err != nil || qty < 0 {
		message(w, r, "Кількість має бути невід'ємним цілим числом")
		return
	}
	if p, ok := store.Get(id); ok && qty > p.Stock {
		message(w, r, "На складі лише "+strconv.Itoa(p.Stock)+" шт. товару «"+p.Name+"»")
		return
	}
	carts.Set(sid, id, qty)
	http.Redirect(w, r, "/cart", http.StatusSeeOther)
}

// ---------- оформлення та оплата ----------

func checkoutPage(w http.ResponseWriter, r *http.Request) {
	d := makeCart(sessionID(w, r))
	if len(d.Lines) == 0 {
		http.Redirect(w, r, "/cart", http.StatusSeeOther)
		return
	}
	render(w, r, "checkout", d)
}

func checkoutHandler(w http.ResponseWriter, r *http.Request) {
	sid := sessionID(w, r)
	cart := carts.Get(sid)
	if len(cart) == 0 {
		message(w, r, "Кошик порожній")
		return
	}
	o := Order{
		Customer: strings.TrimSpace(r.FormValue("customer")),
		Phone:    strings.TrimSpace(r.FormValue("phone")),
		Address:  strings.TrimSpace(r.FormValue("address")),
	}
	if o.Customer == "" || o.Phone == "" || o.Address == "" {
		message(w, r, "Заповніть ПІБ, телефон і адресу доставки")
		return
	}
	last4, err := CheckCard(r.FormValue("card"), r.FormValue("expiry"), r.FormValue("cvv"), time.Now())
	if err != nil {
		message(w, r, "Оплату відхилено: "+err.Error())
		return
	}
	o.Card = "**** **** **** " + last4
	order, err := store.PlaceOrder(o, cart)
	if err != nil {
		message(w, r, err.Error())
		return
	}
	carts.Clear(sid)
	render(w, r, "success", order)
}

// ---------- керування товарами ----------

func adminHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "admin", store.List(""))
}

func addProductHandler(w http.ResponseWriter, r *http.Request) {
	p := Product{
		Name:        strings.TrimSpace(r.FormValue("name")),
		Category:    strings.TrimSpace(r.FormValue("category")),
		Description: strings.TrimSpace(r.FormValue("description")),
	}
	var err1, err2 error
	p.Price, err1 = strconv.ParseFloat(r.FormValue("price"), 64)
	p.Stock, err2 = strconv.Atoi(r.FormValue("stock"))
	if p.Name == "" || p.Category == "" || err1 != nil || err2 != nil || p.Price <= 0 || p.Stock < 0 {
		message(w, r, "Перевірте дані товару: назва і категорія обов'язкові, ціна > 0, кількість >= 0")
		return
	}
	if err := store.Add(p); err != nil {
		message(w, r, err.Error())
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func deleteProductHandler(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	if err := store.Delete(id); err != nil {
		message(w, r, err.Error())
		return
	}
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func ordersHandler(w http.ResponseWriter, r *http.Request) {
	render(w, r, "orders", store.AllOrders())
}

func main() {
	var err error
	store, err = LoadStore("data/shop.json")
	if err != nil {
		log.Fatal("не вдалося завантажити дані: ", err)
	}
	loadTemplates()

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", catalogHandler)
	mux.HandleFunc("GET /cart", cartHandler)
	mux.HandleFunc("POST /cart/add", cartAddHandler)
	mux.HandleFunc("POST /cart/update", cartUpdateHandler)
	mux.HandleFunc("GET /checkout", checkoutPage)
	mux.HandleFunc("POST /checkout", checkoutHandler)
	mux.HandleFunc("GET /admin", adminHandler)
	mux.HandleFunc("POST /admin/products", addProductHandler)
	mux.HandleFunc("POST /admin/products/{id}/delete", deleteProductHandler)
	mux.HandleFunc("GET /admin/orders", ordersHandler)
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("Магазин працює на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
