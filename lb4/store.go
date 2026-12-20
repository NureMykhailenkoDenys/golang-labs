package main

import (
	"encoding/json"
	"errors"
	"os"
	"sort"
	"sync"
	"time"
)

// Дані магазину зберігаються у файлі data/shop.json

type Product struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Price       float64 `json:"price"`
	Stock       int     `json:"stock"`
	Description string  `json:"description"`
}

type OrderItem struct {
	ProductID int     `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Qty       int     `json:"qty"`
}

func (i OrderItem) Sum() float64 { return i.Price * float64(i.Qty) }

type Order struct {
	ID       int         `json:"id"`
	Customer string      `json:"customer"`
	Phone    string      `json:"phone"`
	Address  string      `json:"address"`
	Card     string      `json:"card"` // зберігаються лише останні 4 цифри
	Items    []OrderItem `json:"items"`
	Total    float64     `json:"total"`
	Created  time.Time   `json:"created"`
}

type Store struct {
	mu       sync.Mutex
	path     string
	Products []Product `json:"products"`
	Orders   []Order   `json:"orders"`
	NextID   int       `json:"next_id"`
}

func LoadStore(path string) (*Store, error) {
	s := &Store{path: path, NextID: 1}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, s); err != nil {
		return nil, err
	}
	return s, nil
}

// save викликається під заблокованим м'ютексом
func (s *Store) save() error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0644)
}

func (s *Store) Categories() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	set := map[string]bool{}
	for _, p := range s.Products {
		set[p.Category] = true
	}
	var list []string
	for c := range set {
		list = append(list, c)
	}
	sort.Strings(list)
	return list
}

func (s *Store) List(category string) []Product {
	s.mu.Lock()
	defer s.mu.Unlock()
	var list []Product
	for _, p := range s.Products {
		if category == "" || p.Category == category {
			list = append(list, p)
		}
	}
	return list
}

func (s *Store) Get(id int) (Product, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.Products {
		if p.ID == id {
			return p, true
		}
	}
	return Product{}, false
}

func (s *Store) Add(p Product) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p.ID = s.NextID
	s.NextID++
	s.Products = append(s.Products, p)
	return s.save()
}

func (s *Store) Delete(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.Products {
		if p.ID == id {
			s.Products = append(s.Products[:i], s.Products[i+1:]...)
			return s.save()
		}
	}
	return errors.New("товар не знайдено")
}

// PlaceOrder перевіряє залишки, зменшує їх і зберігає замовлення
func (s *Store) PlaceOrder(o Order, cart map[int]int) (Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	index := map[int]int{}
	for i, p := range s.Products {
		index[p.ID] = i
	}
	o.Items = nil
	o.Total = 0
	for id, qty := range cart {
		i, ok := index[id]
		if !ok {
			return o, errors.New("один із товарів кошика більше не продається")
		}
		if s.Products[i].Stock < qty {
			return o, errors.New("недостатньо товару «" + s.Products[i].Name + "» на складі")
		}
	}
	for id, qty := range cart {
		p := &s.Products[index[id]]
		p.Stock -= qty
		item := OrderItem{ProductID: id, Name: p.Name, Price: p.Price, Qty: qty}
		o.Items = append(o.Items, item)
		o.Total += item.Sum()
	}
	sort.Slice(o.Items, func(a, b int) bool { return o.Items[a].Name < o.Items[b].Name })
	o.ID = len(s.Orders) + 1
	o.Created = time.Now()
	s.Orders = append(s.Orders, o)
	return o, s.save()
}

func (s *Store) AllOrders() []Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]Order(nil), s.Orders...)
}
