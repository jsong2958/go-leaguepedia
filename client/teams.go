package client

import (
	"encoding/json"
	"fmt"
)

type Team struct {
	Name        string `json:"Name"`
	Short       string `json:"Short"`
	Region      string `json:"Region"`
	IsDisbanded string `json:"IsDisbanded"`
	RenamedTo   string `json:"RenamedTo"`
}

func (client *Client) GetTeam(name string) (Team, error) {
	query := Query{
		Tables: "Teams",
		Fields: "Name,Location,IsDisbanded,RenamedTo",
		Where:  fmt.Sprintf("Teams.Name='%s'", name),
	}

	url, err := query.BuildURL()
	if err != nil {
		return Team{}, err
	}

	body, err := client.get(url)
	if err != nil {
		return Team{}, err
	}

	var response Response[Team]
	err = json.NewDecoder(body).Decode(&response)
	if err != nil {
		return Team{}, err
	}

	return response.CargoQuery[0].Title, nil //make this into a helper function in cargo.go
}
