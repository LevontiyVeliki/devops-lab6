package main

import (
	"github.com/LevontiyVeliki/devops-lab6/pb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
	"log"
	"net"
	"net/http"
	"time"
)

func main() {
	ep := makeEndpoints(restaurants{&Repository{rows: map[string]Restaurant{}}})
	listener, err := net.Listen("tcp", ":9090")
	if err != nil {
		log.Fatal(err)
	}
	rpc := grpc.NewServer()
	pb.RegisterRestaurantsServer(rpc, newRPC(ep))
	reflection.Register(rpc)
	go func() { log.Fatal(rpc.Serve(listener)) }()
	web := http.Server{Addr: ":8080", Handler: routes(ep), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(web.ListenAndServe())
}
