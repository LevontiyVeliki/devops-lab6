package main

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"
)

var errMissing = errors.New("not found")
var errInput = errors.New("invalid input")

type Restaurant struct {
	ID      string  `json:"id"`
	Name    string  `json:"name"`
	Address string  `json:"address"`
	Rating  float32 `json:"rating"`
	Open    bool    `json:"open"`
}
type Service interface {
	Create(context.Context, Restaurant) (string, error)
	GetByID(context.Context, string) (Restaurant, error)
	ChangeRating(context.Context, string, float32) error
}
type Repository struct {
	sync.RWMutex
	rows map[string]Restaurant
}
type restaurants struct{ db *Repository }

func valid(r float32) bool { return !math.IsNaN(float64(r)) && r >= 0 && r <= 5 }
func (s restaurants) Create(_ context.Context, r Restaurant) (string, error) {
	if strings.TrimSpace(r.Name) == "" || strings.TrimSpace(r.Address) == "" || !valid(r.Rating) {
		return "", errInput
	}
	s.db.Lock()
	defer s.db.Unlock()
	r.ID = strconv.Itoa(len(s.db.rows) + 1)
	s.db.rows[r.ID] = r
	return r.ID, nil
}
func (s restaurants) GetByID(_ context.Context, id string) (Restaurant, error) {
	s.db.RLock()
	defer s.db.RUnlock()
	r, ok := s.db.rows[id]
	if !ok {
		return r, errMissing
	}
	return r, nil
}
func (s restaurants) ChangeRating(_ context.Context, id string, rating float32) error {
	if !valid(rating) {
		return errInput
	}
	s.db.Lock()
	defer s.db.Unlock()
	r, ok := s.db.rows[id]
	if !ok {
		return errMissing
	}
	r.Rating = rating
	s.db.rows[id] = r
	return nil
}

type Item struct {
	ProductCode string  `json:"product_code"`
	Name        string  `json:"name"`
	UnitPrice   float32 `json:"unit_price"`
	Quantity    int32   `json:"quantity"`
}
type Order struct {
	ID           string `json:"id"`
	CustomerID   string `json:"customer_id"`
	Status       string `json:"status"`
	CreatedOn    int64  `json:"created_on"`
	RestaurantID string `json:"restaurant_id"`
	OrderItems   []Item `json:"order_items"`
}
type orders struct {
	sync.RWMutex
	rows map[string]Order
}

func (o *orders) Create(_ context.Context, v Order) (string, error) {
	if v.CustomerID == "" || v.RestaurantID == "" {
		return "", errInput
	}
	o.Lock()
	defer o.Unlock()
	v.ID = strconv.Itoa(len(o.rows) + 1)
	v.CreatedOn = time.Now().Unix()
	v.Status = "created"
	o.rows[v.ID] = v
	return v.ID, nil
}
func (o *orders) GetByID(_ context.Context, id string) (Order, error) {
	o.RLock()
	defer o.RUnlock()
	v, ok := o.rows[id]
	if !ok {
		return v, errMissing
	}
	return v, nil
}
func (o *orders) ChangeStatus(_ context.Context, id, status string) error {
	if status == "" {
		return errInput
	}
	o.Lock()
	defer o.Unlock()
	v, ok := o.rows[id]
	if !ok {
		return errMissing
	}
	v.Status = status
	o.rows[id] = v
	return nil
}
