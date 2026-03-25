# Transaction Processing Engine

A Go-based backend service that processes card transactions and maintains card balances.

## Features
- **In-Memory Storage**: Uses a thread-safe HashMap to store cards and transaction history.
- **Transaction Processing**: Supports `topup` and `withdraw` operations with PIN validation and balance checks.
- **Security**: PINs are stored as SHA256 hashes. Plaintext PINs are never logged or stored.
- **API Endpoints**:
  - `POST /api/transaction`: Process a transaction.
  - `GET /api/card/balance/{cardNumber}`: Retrieve the current balance.
  - `GET /api/card/transactions/{cardNumber}`: Retrieve transaction history.

## Setup Instructions

### Prerequisites
- Go 1.18+ installed.

### Installation
1. Clone the repository (or extract the files).
2. Initialize the project and fetch dependencies:
   ```bash
   go mod tidy
   ```

### Running the Server
```bash
go run main.go
```
The server will start on `http://localhost:8080`.

## API Examples

### 1. Process Transaction (Top-up)
**Request:**
```bash
curl -X POST http://localhost:8080/api/transaction \
-H "Content-Type: application/json" \
-d '{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "topup",
  "amount": 200
}'
```
**Response:**
```json
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 1200
}
```

### 2. Process Transaction (Withdraw)
**Request:**
```bash
curl -X POST http://localhost:8080/api/transaction \
-H "Content-Type: application/json" \
-d '{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 100
}'
```

### 3. Get Balance
**Request:**
```bash
curl -X GET http://localhost:8080/api/card/balance/4123456789012345
```

### 4. Get Transaction History
**Request:**
```bash
curl -X GET http://localhost:8080/api/card/transactions/4123456789012345
```

## Security Design
- **PIN Hashing**: Uses `crypto/sha256` to hash PINs before storage and comparison.
- **Balance Integrity**: Uses `sync.RWMutex` to ensure thread-safe access to the in-memory database.
- **Validation**: Strict validation for transaction types, amounts, card status, and PIN.
