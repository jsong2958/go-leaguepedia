package client

import (
	"encoding/json"
	"net/url"
)

type Model interface {
	Team
}

type Response[T any] struct {
	CargoQuery []CargoQuery[T] `json:"cargoquery"`
}

type CargoQuery[T any] struct {
	Title T `json:"title"`
}

type Query struct {
	Limit   string
	Tables  string
	Fields  string
	Where   string
	JoinOn  string
	GroupBy string
	Having  string
	OrderBy string
	Offset  string
}

func (client *Client) decodeResponse[T Model](query Query) (T, error) {
	url, err := query.buildURL()
	if err != nil {
		return T{}, err
	}

	body, err := client.get(url)
	if err != nil {
		return T{}, err
	}

	var response Response[T]
	err = json.NewDecoder(body).Decode(&response)
	if err != nil {
		return T{}, err
	}

	return response.CargoQuery[0].Title, nil
}

func (client *Client) getResponse[T Model](query Query) (Response[T], error) {
	url, err := query.buildURL()
	if err != nil {
		return Response[T]{}, err
	}

	body, err := client.get(url)
	if err != nil {
		return Response[T]{}, err
	}

	var response Response[T]
	err = json.NewDecoder(body).Decode(&response)
	if err != nil {
		return Response[T]{}, err
	}

	return response, nil
}

func (q Query) buildURL() (string, error) {
	baseURL, err := url.Parse("https://lol.fandom.com/api.php")
	if err != nil {
		return "", err
	}

	params := url.Values{}
	params.Add("action", "cargoquery")
	params.Add("format", "json")

	if q.Limit != "" {
		params.Add("limit", q.Limit)
	}
	if q.Tables != "" {
		params.Add("tables", q.Tables)
	}
	if q.Fields != "" {
		params.Add("fields", q.Fields)
	}
	if q.Where != "" {
		params.Add("where", q.Where)
	}
	if q.JoinOn != "" {
		params.Add("join_on", q.JoinOn)
	}
	if q.GroupBy != "" {
		params.Add("group_by", q.GroupBy)
	}
	if q.Having != "" {
		params.Add("having", q.Having)
	}
	if q.OrderBy != "" {
		params.Add("order_by", q.OrderBy)
	}
	if q.Offset != "" {
		params.Add("offset", q.Offset)
	}

	baseURL.RawQuery = params.Encode()

	return baseURL.String(), nil
}
