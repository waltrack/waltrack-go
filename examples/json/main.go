package main

import (
	"context"
	"fmt"
	"log"

	"github.com/waltrack/waltrack-go"
)

func main() {
	client, err := waltrack.NewClient("", nil) // reads WALTRACK_API_KEY
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	response, err := client.SearchWalmart(ctx, &waltrack.SearchWalmartParams{Query: "air fryer"})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(response.Body))
}
