# Go City Client

![Build Status](https://github.com/shivamkumarrai/my-reward-assignment/actions/workflows/ci.yml/badge.svg)

A Go module that fetches city information from an HTTP API endpoint. Built with testability in mind using [httpmatter](https://github.com/therewardstore/httpmatter) for HTTP mocking.

## What it does

This module provides a `CityClient` that performs HTTP GET requests to fetch city information:

```
GET http://example.com/cities/{cityName}
```

The client:
- Fetches city data (name, population, country) from the API
- Handles various HTTP response scenarios (success, 404, 500, invalid JSON)
- Is designed with dependency injection for easy testing

> **Note:** The endpoint is not real - this module demonstrates testability and HTTP mocking patterns.

## Project Structure

```
.
├── cities/
│   ├── cities.go          # CityClient implementation
│   ├── cities_test.go     # Unit tests with httpmatter mocking
│   └── testdata/
│       └── cities/        # HTTP fixtures for mock responses
│           ├── request_bangalore.http
│           ├── response_success.http
│           ├── response_not_found.http
│           ├── response_server_error.http
│           └── response_invalid_json.http
├── .github/
│   └── workflows/
│       └── ci.yml         # GitHub Actions CI workflow
├── go.mod
├── go.sum
└── README.md
```

## Running Tests Locally

```bash
# Run all tests
go test ./...

# Run tests with verbose output
go test ./... -v
```

## Test Coverage

The test suite covers:
- ✅ Successful city fetch (200 OK)
- ✅ City not found (404 Not Found)
- ✅ Server error (500 Internal Server Error)
- ✅ Invalid JSON response handling

All tests use [httpmatter](https://github.com/therewardstore/httpmatter) to mock HTTP calls - **no real network calls are made**.

## CI/CD

GitHub Actions automatically runs tests on every push. The build fails if any test fails.

## License

MIT
