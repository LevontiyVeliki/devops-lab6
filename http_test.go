package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRestaurant(t *testing.T) {
	handler := routes(makeEndpoints(restaurants{&Repository{rows: map[string]Restaurant{}}}))
	cases := []struct {
		method, path, body string
		code               int
	}{
		{"POST", "/restaurants", `{"name":"Test","address":"Main","rating":4,"open":true}`, 200},
		{"PATCH", "/restaurants/1/rating", `{"rating":4.5}`, 200},
		{"GET", "/restaurants/1", "", 200},
		{"PATCH", "/restaurants/1/rating", `{"rating":6}`, 400},
		{"GET", "/restaurants/42", "", 404},
	}
	for _, c := range cases {
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, httptest.NewRequest(c.method, c.path, strings.NewReader(c.body)))
		if w.Code != c.code {
			t.Fatalf("%s %s: %d %s", c.method, c.path, w.Code, w.Body.String())
		}
		if c.method == "GET" && c.code == 200 {
			var r Restaurant
			if json.Unmarshal(w.Body.Bytes(), &r) != nil || r.Rating != 4.5 || !r.Open {
				t.Fatal(w.Body.String())
			}
		}
	}
}
