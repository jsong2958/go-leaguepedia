## go-leaguepedia

A Go API wrapper for the [Leaguepedia API](https://lol.fandom.com/wiki/Help:Leaguepedia_API)

## Installation
```sh
go get github.com/jsong2958/go-leaguepedia
```

## Login
Leaguepedia suggests to [create a bot account](https://lol.fandom.com/wiki/Special:BotPasswords) when making queries

Set your environmental variables beforehand. Example (for Windows):
```sh
set LEAGUEPEDIA_USERNAME=bot_username
set LEAGUEPEDIA_PASSWORD=bot_password
```

## Quick Start
```go
package main

import (
	"fmt"
	"log"

	"github.com/jsong2958/go-leaguepedia/client"
)

func main() {
	c, err := client.NewClient() // Create a new client (automatically logs in)
	if err != nil {
		log.Fatal(err)
	}

	team, err := c.GetTeam("Gen.G") // Fetches data about the team "Gen.G"
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%+v\n", team)
}
```

Output:

```json
{
    "Name": "Gen.G",
    "Short": "GEN",
    "Region": "Korea",
    "IsDisbanded": "0", // False
    "RenamedTo": ""
}
```