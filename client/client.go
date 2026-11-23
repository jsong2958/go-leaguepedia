package client

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"os"
)

type Client struct {
	httpClient *http.Client
	baseURL    string
}

type TokenResponse struct {
	BatchComplete string `json:"batchcomplete"`
	Query         struct {
		Tokens struct {
			LoginToken string `json:"logintoken"`
		}
	}
}

type LoginResponse struct {
	Login struct {
		Lguserid   int    `json:"lguserid"`
		Result     string `json:"result"`
		Lgusername string `json:"lgusername"`
		Reason     string `json:"reason"`
	} `json:"login"`
}

func NewClient() (*Client, error) {
	jar, err := cookiejar.New(nil)
	if err != nil {
		return nil, err
	}

	client := &Client{
		httpClient: &http.Client{Jar: jar},
		baseURL:    "https://lol.fandom.com/api.php",
	}

	resp, err := client.httpClient.Get("https://lol.fandom.com/api.php?action=query&meta=tokens&type=login&format=json")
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

	err = client.startClientLogin(username, password, token)
	if err != nil {
		return nil, err
	}

	return client, nil
}

func (client *Client) startClientLogin(username string, password string, token string) error {
	data := url.Values{
		"action":     {"login"},
		"format":     {"json"},
		"lgtoken":    {token},
		"lgname":     {username},
		"lgpassword": {password},
	}

	resp, err := client.httpClient.PostForm(client.baseURL, data)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var loginResponse LoginResponse
	err = json.NewDecoder(resp.Body).Decode(&loginResponse)
	if err != nil {
		return err
	}

	result := loginResponse.Login.Result
	if result != "Success" {
		return errors.New("Failed: " + loginResponse.Login.Reason)
	}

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

	return tokenResponse.Query.Tokens.LoginToken, nil
}

func (client *Client) get(url string) ([]byte, error) {
	resp, err := client.httpClient.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("Unexpected status: " + resp.Status)
	}

	return io.ReadAll(resp.Body)
}
