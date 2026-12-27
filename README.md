# Gin in Go Demo

A small Go web service built with the Gin framework. It loads configuration from YAML, initializes logging, and exposes an API endpoint that returns sample data.

## Requirements

- Go 1.27.5 or later

## Run the service

Run these commands from the project root, where `go.mod` is located:

```powershell
go run .
```

The server listens on port `8090`. Open this URL in a browser or make a GET request:

```text
http://localhost:8090/api/GetData
```

The endpoint returns:

```json
{
  "Data": {
    "Name": "Mark",
    "Age": 30,
    "City": "NY",
    "PinCode": 777
  }
}
```

Stop the server with `Ctrl+C`.

## Project layout

```text
.
├── main.go
├── api/
│   ├── controller/
│   │   └── controller.go
│   └── model/
│       └── model.go
├── config/
│   ├── config.go
│   └── config.yaml
├── logger/
│   └── logger.go
├── middleware/
│   └── middleware.go
├── router/
│   └── router.go
├── go.mod
└── go.sum
```

## How the code works

### Startup: `main.go`

`main` initializes configuration, assigns the loaded configuration to `config.Appconfig`, initializes the logger, and starts the router. The router call blocks while the HTTP server is running.

### Configuration: `config/config.go` and `config/config.yaml`

`config.Init` creates a Viper configuration reader and loads `config/config.yaml`. `config.GetConfig` returns that reader. The YAML file contains:

- `version`: application version, included in request logs.
- `Logging.stdout`: whether logging should go to standard output.
- `Logging.level`: minimum log severity.
- `Logging.path`: log file path when standard output is disabled.
- `server.port`: address used by Gin; currently `:8090`.

Start the app from the project root so the relative configuration and log paths resolve as expected.

### Logging: `logger/logger.go`

`logger.Init` configures Logrus with JSON-formatted log entries, a timestamp format, and the configured log level and output. The package also provides helpers for logging request-specific info, errors, debug messages, and general messages.

### Routing: `router/router.go`

`router.NewRouter` creates a Gin engine, adds the request-logging middleware to the `/api` route group, and registers `GET /api/GetData` with `controller.GetData`. `router.Init` starts the engine on the configured server address.

### Request logging: `middleware/middleware.go`

`middleware.LogRequestInfo` collects request details such as the method, URI, protocol, user agent, referer, client IP, request ID, and application version. It serializes those details for logging, then calls `c.Next()` so the request continues to the route handler.

### Endpoint: `api/controller/controller.go`

`controller.GetData` creates the sample `model.GetData` value, logs that the handler was called, and returns it with HTTP status `200 OK`. Gin serializes the value as a nested JSON object in the `Data` response field.

### Data structure: `api/model/model.go`

`model.GetData` defines the sample response fields: `Name`, `Age`, `City`, and `PinCode`.

## Dependencies and checks

The direct dependencies are Gin (`github.com/gin-gonic/gin`), Logrus (`github.com/sirupsen/logrus`), and Viper (`github.com/spf13/viper`). `go.mod` lists module requirements; `go.sum` contains their checksums.

Compile and run package tests with:

```powershell
go test ./...
```
