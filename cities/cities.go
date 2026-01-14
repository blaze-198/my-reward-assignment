// Package cities provides a client for fetching city information from an external API.
package cities

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// BaseURL is the base URL for the city API endpoint.
const BaseURL = "http://example.com/cities"

// CityResponse represents the data returned by the city API.
type CityResponse struct {
	Name       string `json:"name"`
	Population int    `json:"population"`
	Country    string `json:"country"`
}

// ErrorResponse represents an error response from the API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// CityClient is a client for fetching city information.
// It uses an http.Client for making requests, allowing for easy testing
// with mocked transports.
type CityClient struct {
	httpClient *http.Client
	baseURL    string
}

// NewCityClient creates a new CityClient with the default http.Client.
func NewCityClient() *CityClient {
	return &CityClient{
		httpClient: http.DefaultClient,
		baseURL:    BaseURL,
	}
}

// WithHTTPClient sets a custom http.Client for the CityClient.
// This is useful for testing with mocked transports.
func (c *CityClient) WithHTTPClient(client *http.Client) *CityClient {
	c.httpClient = client
	return c
}

// WithBaseURL sets a custom base URL for the CityClient.
func (c *CityClient) WithBaseURL(url string) *CityClient {
	c.baseURL = url
	return c
}

// FetchCity fetches information about a city by name.
// It returns a CityResponse on success, or an error if the request fails
// or the city is not found.
func (c *CityClient) FetchCity(cityName string) (*CityResponse, error) {
	url := fmt.Sprintf("%s/%s", c.baseURL, cityName)

	resp, err := c.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch city: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Handle non-2xx status codes
	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(body, &errResp); err != nil {
			return nil, fmt.Errorf("request failed with status %d", resp.StatusCode)
		}
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, errResp.Error)
	}

	var cityResp CityResponse
	if err := json.Unmarshal(body, &cityResp); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &cityResp, nil
}
