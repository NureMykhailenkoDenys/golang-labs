package main

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"sync"
)

// Кошики покупців зберігаються в пам'яті сервера,
// покупець визначається за ідентифікатором у cookie

type Carts struct {
	mu    sync.Mutex
	items map[string]map[int]int // сесія -> (id товару -> кількість)
}

func NewCarts() *Carts {
	return &Carts{items: map[string]map[int]int{}}
}

func sessionID(w http.ResponseWriter, r *http.Request) string {
	if c, err := r.Cookie("session"); err == nil && c.Value != "" {
		return c.Value
	}
	b := make([]byte, 16)
	rand.Read(b)
	id := hex.EncodeToString(b)
	http.SetCookie(w, &http.Cookie{Name: "session", Value: id, Path: "/", HttpOnly: true})
	return id
}

func (c *Carts) Get(sid string) map[int]int {
	c.mu.Lock()
	defer c.mu.Unlock()
	res := map[int]int{}
	for k, v := range c.items[sid] {
		res[k] = v
	}
	return res
}

func (c *Carts) Set(sid string, productID, qty int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.items[sid] == nil {
		c.items[sid] = map[int]int{}
	}
	if qty <= 0 {
		delete(c.items[sid], productID)
	} else {
		c.items[sid][productID] = qty
	}
}

func (c *Carts) Add(sid string, productID, qty int) {
	cur := c.Get(sid)[productID]
	c.Set(sid, productID, cur+qty)
}

func (c *Carts) Clear(sid string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, sid)
}

func (c *Carts) Count(sid string) int {
	n := 0
	for _, q := range c.Get(sid) {
		n += q
	}
	return n
}
