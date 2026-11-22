package main

import (
	"fmt"
	"log"

	"github.com/jsong2958/go-leaguepedia/client"
)

func main() {
	fmt.Println("hi")

	client, err := client.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(client)
}
