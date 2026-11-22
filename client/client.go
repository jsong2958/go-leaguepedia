package client

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"net/url"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	token      string
}

type TokenResponse struct {
	BatchComplete string `json:"batchcomplete"`
	Query         struct {
		Tokens struct {
			LoginToken string `json:"logintoken"`
		}
	}
}

func NewClient() (*Client, error) {

	resp, err := http.Get("https://lol.fandom.com/api.php?action=query&meta=tokens&type=login&format=json")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	token, err := getToken(resp)
	if err != nil {
		return nil, err
	}

	username, password, err := getLogin()
	if err != nil {
		return nil, err
	}

	client := &Client{
		httpClient: &http.Client{},
		baseURL:    "https://lol.fandom.com/api.php",
		token:      url.QueryEscape(token),
	}



	return client, nil
}

func 

func getLogin() (string, string, error) {
	var username string

	if val, ok := os.LookupEnv("LEAGUEPEDIA_USERNAME"); ok {
		username = val
	} else {
		return "", "", errors.New("LEAGUEPEDIA_USERNAME not set")
	}

	var password string

	if val, ok := os.LookupEnv("LEAGUEPEDIA_PASSWORD"); ok {
		password = val
	} else {
		return "", "", errors.New("LEAGUEPEDIA_PASSWORD not set")
	}

	return username, password, nil
}

func getToken(resp *http.Response) (string, error) {
	var tokenResponse TokenResponse

	err := json.NewDecoder(resp.Body).Decode(&tokenResponse)
	if err != nil {
		return "", err
	}

	return tokenResponse.Query.Tokens.LoginToken, nil
}
