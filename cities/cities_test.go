package cities

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/therewardstore/httpmatter"
)

func init() {
	// Initialize httpmatter with testdata as the base directory for fixtures
	err := httpmatter.Init(&httpmatter.Config{
		BaseDir:       filepath.Join("testdata"),
		FileExtension: ".http",
	})
	if err != nil {
		panic(err)
	}
}

func TestFetchCity_Success(t *testing.T) {
	// Setup httpmatter to mock the HTTP call
	h := httpmatter.NewHTTP(t, "cities").
		Add("request_bangalore", "response_success").
		Respond(nil)

	h.Init()
	defer h.Destroy()

	// Create client and fetch city
	client := NewCityClient()
	city, err := client.FetchCity("Bangalore")

	// Assertions
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}

	if city.Name != "Bangalore" {
		t.Errorf("expected city name 'Bangalore', got '%s'", city.Name)
	}

	if city.Population != 12000000 {
		t.Errorf("expected population 12000000, got %d", city.Population)
	}

	if city.Country != "India" {
		t.Errorf("expected country 'India', got '%s'", city.Country)
	}
}

func TestFetchCity_NotFound(t *testing.T) {
	// Setup httpmatter to mock 404 response
	h := httpmatter.NewHTTP(t, "cities").
		Add("request_bangalore", "response_not_found").
		Respond(nil)

	h.Init()
	defer h.Destroy()

	// Create client and fetch city
	client := NewCityClient()
	city, err := client.FetchCity("Bangalore")

	// Assertions
	if city != nil {
		t.Errorf("expected nil city, got: %+v", city)
	}

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "404") {
		t.Errorf("expected error to contain '404', got: %v", err)
	}

	if !strings.Contains(err.Error(), "city not found") {
		t.Errorf("expected error to contain 'city not found', got: %v", err)
	}
}

func TestFetchCity_ServerError(t *testing.T) {
	// Setup httpmatter to mock 500 response
	h := httpmatter.NewHTTP(t, "cities").
		Add("request_bangalore", "response_server_error").
		Respond(nil)

	h.Init()
	defer h.Destroy()

	// Create client and fetch city
	client := NewCityClient()
	city, err := client.FetchCity("Bangalore")

	// Assertions
	if city != nil {
		t.Errorf("expected nil city, got: %+v", city)
	}

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "500") {
		t.Errorf("expected error to contain '500', got: %v", err)
	}

	if !strings.Contains(err.Error(), "internal server error") {
		t.Errorf("expected error to contain 'internal server error', got: %v", err)
	}
}

func TestFetchCity_InvalidJSON(t *testing.T) {
	// Setup httpmatter to mock invalid JSON response
	h := httpmatter.NewHTTP(t, "cities").
		Add("request_bangalore", "response_invalid_json").
		Respond(nil)

	h.Init()
	defer h.Destroy()

	// Create client and fetch city
	client := NewCityClient()
	city, err := client.FetchCity("Bangalore")

	// Assertions
	if city != nil {
		t.Errorf("expected nil city, got: %+v", city)
	}

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !strings.Contains(err.Error(), "failed to parse response") {
		t.Errorf("expected error to contain 'failed to parse response', got: %v", err)
	}
}
