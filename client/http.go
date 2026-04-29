package client

import (
	"io"
	"log"
	"net/http"
	"time"
)

type HTTPClient struct {
	client *http.Client
}

func NewHTTPClient() *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: 5 * time.Second,
		},
	}
}

func (c *HTTPClient) Get(url string) ([]byte, error) {
	// make the HTTP GET request
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		log.Println("error while creating the HTTP GET request: ", err)
		return nil, err
	}

	req.Header.Set("Accept", "application/geo+json")

	resp, err := c.client.Do(req)
	if err != nil {
		log.Println("error while making the HTTP GET request: ", err)
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println("error while reading the HTTP response body: ", err)
		return nil, err
	}

	return body, nil
}
