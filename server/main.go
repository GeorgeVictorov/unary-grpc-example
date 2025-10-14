package main

import (
	"context"
	"fmt"
	"log"
	"math/rand/v2"
	"net"

	"github.com/GeorgeVictorov/unary-grpc-example/server/protofiles/greetpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/status"
)

const ERROR_RATE = 0.3

var addr = "localhost:8080"

type server struct {
	greetpb.UnimplementedGreetServiceServer
}

func (s server) Greet(ctx context.Context, req *greetpb.GreetRequest) (*greetpb.GreetResponse, error) {
	log.Printf("[+] Received request: user=%s, country=%s", req.UserName, req.CountryCode)

	// sim an error with ERROR_RATE prob
	if rand.Float32() < ERROR_RATE {
		log.Printf("[-] Simulated transient error for user=%s, country=%s", req.UserName, req.CountryCode)
		return nil, status.Error(codes.Unavailable, "temporary unavailable, please retry")
	}

	var greeting string

	switch req.CountryCode {
	case "us":
		greeting = "hello " + req.UserName
	case "mx":
		greeting = "Hola " + req.UserName
	default:
		greeting = "Hola/Hello " + req.UserName
	}

	return &greetpb.GreetResponse{
		Result: greeting,
	}, nil
}

func main() {
	creds, err := credentials.NewServerTLSFromFile("certs/server.crt", "certs/server.key")
	if err != nil {
		panic(err)
	}
	listener, err := net.Listen("tcp", addr)

	if err != nil {
		panic(err)
	}

	fmt.Println("starting server")

	s := grpc.NewServer(grpc.Creds(creds))
	greetpb.RegisterGreetServiceServer(s, server{})

	if err := s.Serve(listener); err != nil {
		panic(err)
	}
}
