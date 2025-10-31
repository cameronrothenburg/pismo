# Pismo Account and Transactions API

A REST API for managing customer accounts and transactions with thread-safe in-memory storage.

## Requirements

- Go 1.23 or higher (for local development)
- Docker and Docker Compose (for containerised deployment)

## Running the Application

### Using Docker

Build and run with Docker Compose:

```bash
docker-compose up --build
```

Or using Docker directly:

```bash
docker build -t pismo-api .
docker run -p 8080:8080 pismo-api
```

The server will start on `http://localhost:8080`

### Using Go

Start the server:

```bash
go run .
```

The server will start on `http://localhost:8080`

## Running Tests

Run all tests:

```bash
go test -v
```

Run tests with race detection:

```bash
go test -race -v
```

## API Endpoints

### Create Account

Creates a new account with a unique document number.

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number":"12345678900"}'
```

Response:

```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

### Get Account

Retrieves an account by ID.

```bash
curl -X GET http://localhost:8080/accounts/1
```

Response:

```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

### Create Transaction

Creates a transaction for an account. Amounts are automatically normalised based on operation type.

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"operation_type_id":1,"amount":50.0}'
```

Response:

```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 1,
  "amount": 50
}
```

## Operation Types

- `1` - Purchase (stored as negative amount)
- `2` - Instalment Purchase (stored as negative amount)
- `3` - Withdrawal (stored as negative amount)
- `4` - Payment (stored as positive amount)

## Testing Examples

Create an account:

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number":"12345678900"}'
```

Create a purchase transaction:

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"operation_type_id":1,"amount":50.0}'
```

Create a payment transaction:

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"operation_type_id":4,"amount":60.0}'
```

Get account details:

```bash
curl -X GET http://localhost:8080/accounts/1
```

## Error Responses

Duplicate document number:

```bash
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number":"12345678900"}'
```

Response (409 Conflict):

```json
{
  "error": "document number already exists"
}
```

Account not found:

```bash
curl -X GET http://localhost:8080/accounts/999
```

Response (404 Not Found):

```json
{
  "error": "account not found"
}
```

Invalid operation type:

```bash
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"operation_type_id":99,"amount":50.0}'
```

Response (400 Bad Request):

```json
{
  "error": "invalid operation type"
}
```

## Implementation Details

The application uses an in-memory key-value store with mutex-based concurrency control. All operations are thread-safe and have been tested for race conditions.

Key concurrency features:

- RWMutex for read/write separation
- Atomic ID generation
- Duplicate document number prevention under concurrent load
