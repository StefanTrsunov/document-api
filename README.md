# Document API

A RESTful microservice for managing documents with advanced search capabilities, built with Go using the standard `net/http` package.

## Contents

* [Document API](#document-api)
* [Project Structure](#project-structure)
* [Building and Running](#building-and-running)
  * [Build and run locally with go](#build-and-run-locally-with-go)
  * [Build and run with docker](#build-and-run-with-docker)
* [Endpoints](#endpoints)
  * [Health Check](#health-check)
  * [Document Operations](#document-operations)
  * [Document Structure](#document-structure)
  * [Search Examples](#search-examples)
* [Usage Examples](#usage-examples)
* [Testing](#testing)

## Project Structure

```mermaid
graph TD
   root-->config;
   root-->errors;
   root-->logger;
   root-->repositories;
   root-->rest;

   repositories-->document

   rest-->document
```

### Folders

- **config**  
  Contains all configuration management for the project including server settings (port, address) and future database configurations.

- **errors**  
  Contains comprehensive error handling utilities, custom error types, and HTTP error response wrappers for REST APIs.

- **logger**  
  Provides structured logging functionality with HTTP middleware to log all incoming requests and responses for monitoring and debugging.

- **repositories**  
  Contains the data access layer with repository interfaces and implementations for document storage and retrieval operations.

- **rest**  
  Houses all REST API logic including HTTP handlers, routing, request/response models, and business logic for document operations.


## Building and Running

### Build and run locally with go

1. **Clone and navigate to the project:**

   ```bash
   cd /home/stefan/projects/document-ip
   ```

2. **Install dependencies:**

   ```bash
   go mod tidy
   ```

3. **Run tests:**

   ```bash
   go test ./...
   ```

4. **Start the server:**

   ```bash
   go run main.go
   ```

5. **Server will start on port 8080**

   * Health check: <http://localhost:8080/health>
   * API base: <http://localhost:8080/api/document>

### Build and run with docker

1. **Build the Docker image:**

   ```bash
   docker build -t document-api .
   ```

2. **Run the container:**

   ```bash
   docker run -p 8080:8080 document-api
   ```

## Endpoints

### Health Check

```bash
GET /health
```

### Document Operations

```bash
POST   /api/document              - Create a new document
GET    /api/document              - Get all documents
GET    /api/document/:id          - Get document by ID
DELETE /api/document/:id          - Delete document by ID
GET    /api/document/search?q=... - Search documents
```

### Document Structure

```json
{
  "id": 1,
  "name": "Document Name",
  "description": "Document Description"
}
```

### Search Examples

#### Simple Terms

```bash
GET /api/document/search?q=programming
```

#### AND Operations

```bash
GET /api/document/search?q=go+AND+programming
GET /api/document/search?q=tutorial+AND+python
```

#### OR Operations

```bash
GET /api/document/search?q=go OR python
GET /api/document/search?q=tutorial OR guide
```

#### NOT Operations

```bash
GET /api/document/search?q=programming NOT python
GET /api/document/search?q=Go+NOT+javascript
```

#### Complex Queries with Parentheses

```bash
GET /api/document/search?q=+go+OR+python+ AND programming
GET /api/document/search?q=programming AND go OR guide
GET /api/document/search?q=tutorial OR guide AND python
```

## Usage Examples

### Create a Document

```bash
curl -X POST http://localhost:8080/api/document \
  -H "Content-Type: application/json" \
  -d '{"name": "Go Programming Tutorial", "description": "Learn Go programming language basics"}'
```

### Get All Documents

```bash
curl http://localhost:8080/api/document
```

### Get Document by ID

```bash
curl http://localhost:8080/api/document/{document-id}
```

### Search Documents

```bash
# Simple search
curl "http://localhost:8080/api/document/search?q=programming"

# Complex search
curl "http://localhost:8080/api/document/search?q=go+OR+python+AND+programming"
```

### Delete Document

```bash
curl -X DELETE http://localhost:8080/api/document/{document-id}
```

## Testing

Run all tests with coverage:

```bash
go test -v -cover ./...
```

Run specific test packages:

```bash
# Test repository layer
go test ./repositories

# Test REST handlers
go test ./rest
```