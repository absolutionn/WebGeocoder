// internal/geocoder/client.go
package geocoder

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const apiBaseURL = "https://api.opencagedata.com/geocode/v1/json"

type Client struct {
	apiKey string
}

func NewClient(apiKey string) *Client {
	return &Client{apiKey: apiKey}
}

type Response struct {
	Results []*Result `json:"results"`
}

type Result struct {
	Formatted *string `json:"formatted"`
	Geometry  struct {
		Lat *float64 `json:"lat"`
		Lng *float64 `json:"lng"`
	} `json:"geometry"`
}

func (c *Client) Geocode(query string) (*Result, error) {
	requestURL := fmt.Sprintf("%s?q=%s&key=%s", apiBaseURL, url.QueryEscape(query), c.apiKey)
	resp, err := http.Get(requestURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var apiResponse Response
	json.NewDecoder(resp.Body).Decode(&apiResponse)

	if len(apiResponse.Results) == 0 {
		return nil, nil
	}
	return apiResponse.Results[0], nil
}
