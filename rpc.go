package main

import (
	"context"
	"github.com/LevontiyVeliki/devops-lab6/pb"
	kit "github.com/go-kit/kit/transport/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type rpcServer struct {
	pb.UnimplementedRestaurantsServer
	create, get, update *kit.Server
}

func newRPC(ep endpoints) *rpcServer {
	return &rpcServer{
		create: kit.NewServer(ep.create, func(_ context.Context, x any) (any, error) {
			r := x.(*pb.Restaurant)
			return Restaurant{Name: r.Name, Address: r.Address, Rating: r.Rating, Open: r.Open}, nil
		}, func(_ context.Context, x any) (any, error) { return &pb.ID{Id: x.(ID).ID}, nil }),
		get: kit.NewServer(ep.get, func(_ context.Context, x any) (any, error) { return x.(*pb.ID).Id, nil }, func(_ context.Context, x any) (any, error) {
			r := x.(Restaurant)
			return &pb.Restaurant{Id: r.ID, Name: r.Name, Address: r.Address, Rating: r.Rating, Open: r.Open}, nil
		}),
		update: kit.NewServer(ep.update, func(_ context.Context, x any) (any, error) {
			r := x.(*pb.Rating)
			return patch{ID: r.Id, Rating: &r.Rating}, nil
		}, func(_ context.Context, _ any) (any, error) { return &pb.Empty{}, nil }),
	}
}
func rpcError(err error) error {
	if err == errMissing {
		return status.Error(codes.NotFound, err.Error())
	}
	if err == errInput {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	return err
}
func (s *rpcServer) Create(c context.Context, r *pb.Restaurant) (*pb.ID, error) {
	_, x, e := s.create.ServeGRPC(c, r)
	if e != nil {
		return nil, rpcError(e)
	}
	return x.(*pb.ID), nil
}
func (s *rpcServer) GetByID(c context.Context, r *pb.ID) (*pb.Restaurant, error) {
	_, x, e := s.get.ServeGRPC(c, r)
	if e != nil {
		return nil, rpcError(e)
	}
	return x.(*pb.Restaurant), nil
}
func (s *rpcServer) ChangeRating(c context.Context, r *pb.Rating) (*pb.Empty, error) {
	_, x, e := s.update.ServeGRPC(c, r)
	if e != nil {
		return nil, rpcError(e)
	}
	return x.(*pb.Empty), nil
}
