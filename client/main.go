package main

import (
	"context"
	"log"
	"sync"

	"github.com/GeorgeVictorov/unary-grpc-example/client/protofiles/greetpb"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

var (
	addr = "localhost:8080"

	retryPolicy = `{
            "methodConfig": [{
                "name": [{"service": "protofiles.GreetService"}],

                "retryPolicy": {
                    "MaxAttempts": 4,
                    "InitialBackoff": ".01s",
                    "MaxBackoff": ".01s",
                    "BackoffMultiplier": 1.0,
                    "RetryableStatusCodes": [ "UNAVAILABLE" ]
                }
            }]
        }`
)

func main() {
	creds, err := credentials.NewClientTLSFromFile("certs/server.crt", "localhost")
	if err != nil {
		panic(err)
	}
	cc, err := grpc.Dial(
		addr,
		grpc.WithTransportCredentials(creds),
		grpc.WithDefaultServiceConfig(retryPolicy),
	)

	if err != nil {
		panic(err)
	}

	defer cc.Close()

	c := greetpb.NewGreetServiceClient(cc)

	var wg sync.WaitGroup

	users := []struct {
		name        string
		countryCode string
	}{
		{"George", "us"},
		{"Eugene", "mx"},
	}

	for _, u := range users {
		wg.Add(1)
		go func(name, code string) {
			defer wg.Done()
			getGreeting(name, code, c)
		}(u.name, u.countryCode)
	}

	wg.Wait()

}

func getGreeting(name string, countryCode string, c greetpb.GreetServiceClient) {
	log.Println("creating greeting")

	res, err := c.Greet(context.Background(), &greetpb.GreetRequest{
		CountryCode: countryCode,
		UserName:    name,
	})

	if err != nil {
		log.Printf("[-] Error calling Greet for user=%s: %v", name, err)
		return
	}

	log.Println(res.Result)
}
