package client

import (
	"fmt"
	"strings"
)

type Team struct {
	Name        string `json:"Name"`
	Short       string `json:"Short"`
	Region      string `json:"Region"`
	IsDisbanded string `json:"IsDisbanded"`
	RenamedTo   string `json:"RenamedTo"`
}

func (client *Client) GetTeam(name string) (Team, error) {
	whereQuery := fmt.Sprintf("Teams.Name='%s'", name)
	query := newQuery(whereQuery)

	return client.decodeResponse(query)
}

func (client *Client) GetTeams(names ...string) (map[string]Team, error) {
	conditions := make([]string, len(names))
	for i, name := range names {
		conditions[i] = fmt.Sprintf("Teams.Name='%s'", name)
	}

	whereQuery := strings.Join(conditions, " OR ")
	query := newQuery(whereQuery)

	response, err := client.getResponse(query)
	if err != nil {
		return nil, err
	}

	teamMap := make(map[string]Team)
	for _, team := range response.CargoQuery {
		teamName := team.Title.Name

		teamMap[teamName] = team.Title
	}

	return teamMap, nil
}

func newQuery(whereQuery string) Query {
	return Query{
		Tables: "Teams",
		Fields: "Name,Short,Region,IsDisbanded,RenamedTo",
		Where:  whereQuery,
	}
}
