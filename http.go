package main

import (
	"context"
	"encoding/json"
	kit "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"io"
	"net/http"
)

func decode[T any](_ context.Context, r *http.Request) (any, error) {
	var v T
	d := json.NewDecoder(io.LimitReader(r.Body, 1<<20))
	d.DisallowUnknownFields()
	if d.Decode(&v) != nil || d.Decode(new(any)) != io.EOF {
		return nil, errInput
	}
	if p, ok := any(&v).(*patch); ok {
		p.ID = mux.Vars(r)["id"]
	}
	return v, nil
}
func routes(ep endpoints) http.Handler {
	router := mux.NewRouter()
	opt := kit.ServerErrorEncoder(func(_ context.Context, e error, w http.ResponseWriter) {
		code := 400
		if e == errMissing {
			code = 404
		}
		http.Error(w, e.Error(), code)
	})
	add := func(path, field string, set endpoints, create kit.DecodeRequestFunc) {
		router.Handle(path, kit.NewServer(set.create, create, kit.EncodeJSONResponse, opt)).Methods("POST")
		router.Handle(path+"/{id}", kit.NewServer(set.get, func(_ context.Context, r *http.Request) (any, error) { return mux.Vars(r)["id"], nil }, kit.EncodeJSONResponse, opt)).Methods("GET")
		router.Handle(path+"/{id}/"+field, kit.NewServer(set.update, decode[patch], kit.EncodeJSONResponse, opt)).Methods("PATCH")
	}
	add("/restaurants", "rating", ep, decode[Restaurant])
	add("/orders", "status", orderEndpoints(&orders{rows: map[string]Order{}}), decode[Order])
	return router
}
