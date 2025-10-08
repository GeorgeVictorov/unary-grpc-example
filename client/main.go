package main

import (
	"context"
	"log"

	"github.com/GeorgeVictorov/unary-grpc-example/client/protofiles/greetpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

func main() {
	creds, err := credentials.NewClientTLSFromFile("certs/server.crt", "localhost")
	if err != nil {
		panic(err)
	}
	cc, err := grpc.Dial("localhost:8080", grpc.WithTransportCredentials(creds))

	if err != nil {
		panic(err)
	}

	defer cc.Close()

	c := greetpb.NewGreetServiceClient(cc)

	getGreeting("George", "us", c)
	getGreeting("Eugene", "mx", c)
}

func getGreeting(name string, countryCode string, c greetpb.GreetServiceClient) {
	log.Println("creating greeting")

	res, err := c.Greet(context.Background(), &greetpb.GreetRequest{
		CountryCode: countryCode,
		UserName:    name,
	})

	if err != nil {
		log.Println("error: ", err)
		panic(err)
	}

	log.Println(res.Result)
}
