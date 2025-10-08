package main

import (
	"context"
	"log"

	"github.com/GeorgeVictorov/unary-grpc-example/client/protofiles/greetpb"
	"google.golang.org/grpc"
)

func main() {
	cc, err := grpc.Dial("localhost:8080", grpc.WithInsecure())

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
