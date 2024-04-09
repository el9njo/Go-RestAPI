package customhttp

import (
	"log"
	"net/http"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
}

type CustomClient struct {
	Client http.Client
}

func (c *CustomClient) Do(req *http.Request) (*http.Response, error) {
	res, err := c.Client.Do(req)
	if err != nil {
		return nil, err
	}

	return res, nil
}

type MockClient struct {
	Client http.Client
}

func (mc *MockClient) Do(req *http.Request) (*http.Response, error) {
	res, err := mc.Client.Do(req)
	if err != nil {
		return nil, err
	}
	log.Println("MADE MOCK REQUEST TO HTTPTEST SERVER ON: ", req.URL.RawPath)
	return res, nil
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
