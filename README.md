# Go Practice

A hands-on Go learning repository documenting the journey from fundamentals to real-world applications. It contains practical exercises and projects covering language concepts, tools, libraries, testing, APIs, and backend development.

## Projects

### 1. Getting Started

Basic Go getting started examples and fundamentals.

### 2. Gin Quickstart

A quick introduction to building web applications using the Gin web framework.

### 3. Go Modules

Contains modular Go projects demonstrating:

- **greetings**: A greetings library with random message formats
- **hello**: A hello world application that uses the greetings module

### 4. Web Service Gin

A web service built with the Gin framework, demonstrating REST API patterns.

## Prerequisites

- Go 1.27.4 or later
- Git

## Getting Started

Each project directory contains its own `go.mod` file and can be run independently:

```bash
# Navigate to any project directory
cd <project-directory>

# Run the project
go run .

# Run tests (if available)
go test -v
```

## Testing

To run tests for the greetings module:

```bash
cd go-modules/greetings
go test -v
```

To run tests for the hello module:

```bash
cd go-modules/hello
go test -v
```

## Repository Structure

```
practice-go/
├── getting-started/          # Basic Go examples
├── gin-quickstart/           # Gin web framework quickstart
├── go-modules/               # Go modules examples
│   ├── greetings/           # Greetings library
│   └── hello/               # Hello world app
└── web-service-gin/         # Web service with Gin
```

## License

This is a practice repository for learning Go programming.
