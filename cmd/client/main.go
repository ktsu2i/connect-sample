package main

import (
	greetv1 "connect-sample/gen/greet/v1"
	"connect-sample/gen/greet/v1/greetv1connect"
	"context"
	"log"
	"net/http"
)

func main() {
	client := greetv1connect.NewGreetServiceClient(
		http.DefaultClient,
		"http://localhost:8080",
	)
	res, err := client.Greet(
		context.Background(),
		&greetv1.GreetRequest{Name: "John"},
	)
	if err != nil {
		log.Println(err)
		return
	}
	log.Println(res.Greeting)
}
