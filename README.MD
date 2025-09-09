# API Docs CSV Exporter

A CLI tool written in Go to fetch OpenAPI/Swagger documentation from a given URL, extract all API endpoint paths and HTTP methods, and export them to a CSV file.

## Features

- Fetches OpenAPI/Swagger JSON from a remote URL
- Extracts all endpoint paths and HTTP methods
- Exports the endpoints to a CSV file for easy analysis

## Usage

### Prerequisites

- Go 1.18 or newer

### Build

```sh
go build -o api-docs-csv ./cmd/api-docs-csv
```

### Run

```sh
./api-docs-csv -url https://example.com/v2/api-docs
```

Or using `make` (if you have a Makefile):

```sh
make run URL=https://example.com/v2/api-docs
```

### Output

A CSV file named `<service>_endpoints.csv` will be generated in the project directory, containing all API paths and methods.

## Project Structure

```
cmd/api-docs-csv/      # CLI entrypoint
pkg/fetcher/           # Fetches API docs from URL
pkg/parser/            # Parses service name and API docs
pkg/exporter/          # Exports endpoints to CSV
```

## Example CSV Output

| Path         | Method |
|--------------|--------|
| /users       | GET    |
| /users       | POST   |
| /users/{id}  | GET    |
| ...          | ...    |
