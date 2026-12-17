package main

import (
	"context"
	"github.com/go-kit/kit/endpoint"
)

type ID struct {
	ID string `json:"id"`
}
type patch struct {
	ID     string   `json:"-"`
	Rating *float32 `json:"rating"`
	Status string   `json:"status"`
}
type endpoints struct{ create, get, update endpoint.Endpoint }

func makeEndpoints(s Service) endpoints {
	return endpoints{
		func(c context.Context, x any) (any, error) { id, e := s.Create(c, x.(Restaurant)); return ID{id}, e },
		func(c context.Context, x any) (any, error) { return s.GetByID(c, x.(string)) },
		func(c context.Context, x any) (any, error) {
			v := x.(patch)
			if v.Rating == nil {
				return nil, errInput
			}
			return struct{}{}, s.ChangeRating(c, v.ID, *v.Rating)
		},
	}
}
func orderEndpoints(o *orders) endpoints {
	return endpoints{
		func(c context.Context, x any) (any, error) { id, e := o.Create(c, x.(Order)); return ID{id}, e },
		func(c context.Context, x any) (any, error) { return o.GetByID(c, x.(string)) },
		func(c context.Context, x any) (any, error) {
			v := x.(patch)
			return struct{}{}, o.ChangeStatus(c, v.ID, v.Status)
		},
	}
}
