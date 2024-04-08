package customhttp

import (
	"net/http"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type CustomClient struct {
	Client http.Client
}

func (c *CustomClient) Do(req *http.Request) (*http.Response, error) {
	
	return nil,nil
}

func Get(client *http.Client, url string) (*http.Response, error) {
	r, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	r.Header.Add("Content-Type", "application/json")

	res, err := client.Do(r)
	if err != nil {
		return nil, err
	}

	return res, nil
}