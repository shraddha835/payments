# Payment Processing Engine

A simple backend service in Go that processes card transactions and maintains card balances. Simulates a payment switch authorization engine.

## Features
- In-memory card storage
- Transaction API (withdraw/topup)
- Transaction logging
- Balance and transaction history APIs
- Secure PIN handling (SHA-256)

## Setup
1. Install Go (https://golang.org/dl/)
2. Clone this repo
3. Run:

```
go run .
```

Server runs at http://localhost:8080

## API Endpoints

### 1. POST /api/transaction
Request:
```
{
  "cardNumber": "4123456789012345",
  "pin": "1234",
  "type": "withdraw",
  "amount": 200
}
```

#### Success Response
```
{
  "status": "SUCCESS",
  "respCode": "00",
  "balance": 800
}
```

#### Failure Examples
- Invalid Card:
```
{"status":"FAILED","respCode":"05","message":"Invalid card"}
```
- Invalid PIN:
```
{"status":"FAILED","respCode":"06","message":"Invalid PIN"}
```
- Insufficient Balance:
```
{"status":"FAILED","respCode":"99","message":"Insufficient balance"}
```

### 2. GET /api/card/balance/{cardNumber}
Response:
```
{"balance": 800}
```

### 3. GET /api/card/transactions/{cardNumber}
Response:
```
[
  {
    "transactionId": "...",
    "cardNumber": "4123456789012345",
    "type": "withdraw",
    "amount": 200,
    "status": "SUCCESS",
    "timestamp": "..."
  }
]
```

## Example Requests

### Curl
Withdraw:
```
curl -X POST http://localhost:8080/api/transaction -H "Content-Type: application/json" -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'
```

Get Balance:
```
curl http://localhost:8080/api/card/balance/4123456789012345
```

Get Transactions:
```
curl http://localhost:8080/api/card/transactions/4123456789012345
```

### Postman
Import the above requests as examples.

## Notes
- PINs are never logged or stored in plaintext.
- All data is in-memory; restarting the server resets all data.
