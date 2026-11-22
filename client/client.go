package client

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
	loginresp  string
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

	token, err := fetchToken(resp)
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
	}

	err = client.startClientLogin(username, password, token)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func (client *Client) startClientLogin(username string, password string, token string) error {
	data := url.Values{
		"action":         {"clientlogin"},
		"format":         {"json"},
		"loginreturnurl": {"http://127.0.0.1:5000/"},
		"logintoken":     {token},
		"username":       {username},
		"password":       {password},
	}

	resp, err := http.PostForm(client.baseURL, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	fmt.Println(token)
	client.loginresp = string(body)

	return nil
}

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

func fetchToken(resp *http.Response) (string, error) {
	var tokenResponse TokenResponse

	err := json.NewDecoder(resp.Body).Decode(&tokenResponse)
	if err != nil {
		return "", err
	}

	return url.QueryEscape(tokenResponse.Query.Tokens.LoginToken), nil
}
