package customhttp

import (
	"log"
	"bytes"
	"net/http"
)

type HTTPClient interface {
	Do(req *http.Request) (*http.Response, error)
	Get(url string)	(*http.Response, error)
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
func (c *CustomClient) Get(url string) (*http.Response, error) {
	r, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	r.Header.Add("Content-Type", "application/json")

	res, err := c.Client.Do(r)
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
	
	log.Println("MADE MOCK REQUEST TO HTTPTEST SERVER: " + req.URL.Path)


	return res, nil
}

func (mc *MockClient) Get(url string) (*http.Response, error) {
	r, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	r.Header.Add("Content-Type", "application/json")

	res, err := mc.Client.Do(r)
	if err != nil {
		return nil, err
	}

	return res, nil
}
func Post(url string, content []byte) (*http.Response, error) {
	r, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(content))
	if err != nil {
		return nil, err
	}

	r.Header.Add("content-Type", "application/json")

	client := http.Client{}
	res, err := client.Do(r)
	if err != nil {
		return nil, err
	}

	return res, nil
}

