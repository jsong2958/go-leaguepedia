package main

import (
	"fmt"
	"log"

	"github.com/jsong2958/go-leaguepedia/client"
)

func main() {
	c, err := client.NewClient()
	if err != nil {
		log.Fatal(err)
	}

	team, err := c.GetTeam("Gen.G")
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(team)
}
