# Stocky – Stock Rewards Management System

## 1. Project Overview

Stocky is a backend application developed using Go (Golang) that manages stock-based rewards for users.

The application allows users to receive stock rewards for activities such as referrals and other predefined events. It tracks stock allocations, maintains ledger entries, calculates applicable fees, and provides portfolio valuations using stock prices.

The system uses PostgreSQL for persistent storage and follows Hexagonal Architecture (Ports and Adapters) to separate business logic from infrastructure and external dependencies.

### Key Features

- User registration.
- Stock reward allocation.
- Stock price retrieval.
- Brokerage and applicable fee calculation.
- Ledger-based transaction management.
- Daily stock reward summary.
- Historical reward valuation in INR.
- User statistics.
- Current portfolio valuation.
- Idempotency support to prevent duplicate reward processing.

---

## 2. Technology Stack

| Technology | Purpose |
|---|---|
| Go (Golang) | Backend development |
| Gin | HTTP routing and API handling |
| PostgreSQL | Relational database |
| Logrus | Structured application logging |
| pgx | PostgreSQL driver |
| UUID | Idempotency key generation and identification |
| godotenv | Environment variable management |
| REST API | Communication between clients and backend |

---

## 3. Project Architecture

The application follows Hexagonal Architecture, also known as Ports and Adapters Architecture.

This architecture separates business logic from external dependencies such as databases, HTTP frameworks, and third-party services.

### Directory Structure

```text
stocky/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── domain/
│   │
│   ├── application/
│   │   ├── ports/
│   │   └── usecase/
│   │
│   ├── adapters/
│   │   ├── inbound/
│   │   │   └── http/
│   │   │       ├── handler/
│   │   │       └── middleware/
│   │   │
│   │   └── outbound/
│   │       ├── postgres/
│   │       ├── priceprovider/
│   │       └── feeprovider/
│   │
│   └── config/
│
├── migrations/
│   └── 001_init.sql
│
├── postman/
│   └── Stocky - Assignment.postman_collection.json
│
├── .env.example
├── .gitignore
├── go.mod
├── go.sum
└── README.md
```

### Architecture Components

**1. Domain Layer**

Contains the core business entities and business rules.

Examples:
- User
- Reward
- Stock
- Ledger Account
- Ledger Transaction
- Ledger Entry

The domain layer does not depend on the database or HTTP framework.

**2. Application Layer**

Contains use cases that implement application-specific business operations.

Examples:
- Create User
- Create Reward
- Get Today's Stocks
- Get Historical INR
- Get Statistics
- Get Portfolio

The application layer defines interfaces (ports) for external dependencies.

**3. Inbound Adapters**

Handle incoming HTTP requests.

The Gin handlers:
- Receive and validate requests.
- Call the corresponding use cases.
- Convert results into HTTP responses.
- Return appropriate HTTP status codes.

**4. Outbound Adapters**

Implement the interfaces defined by the application layer.

Examples:

- PostgreSQL adapter: Handles database operations.
- Price provider: Retrieves stock prices.
- Fee provider: Calculates brokerage and applicable charges.

**5. Configuration Layer**

Handles application configuration, including database connection details and server settings.

### Request Flow

```text
Client
  |
  v
Gin HTTP Handler
  |
  v
Application Use Case
  |
  v
Domain Business Logic
  |
  v
Application Ports
  |
  v
Outbound Adapters
  |
  +------ PostgreSQL
  |
  +------ Stock Price Provider
  |
  +------ Fee Provider
```

This structure makes the application easier to maintain, test, and extend.

---

## 4. API Specifications

Base URL:

```text
http://localhost:8080/api/v1
```

### 4.1 Create User

**Endpoint**

```http
POST /api/v1/users
```

Creates a new user.

**Request Body**

```json
{
  "name": "John",
  "email": "john@example.com",
  "phone_number": "9876543210"
}
```

**Successful Response – 201 Created**

```json
{
  "data": {
    "id": 12,
    "name": "John",
    "email": "john@example.com",
    "phone_number": "9876543210"
  }
}
```

**Possible Status Codes**

| Status | Description |
|---|---|
| 201 | User created successfully |
| 400 | Invalid request |
| 409 | Email or phone number already exists |
| 500 | Internal server error |

### 4.2 Create Stock Reward

**Endpoint**

```http
POST /api/v1/reward
```

Allocates a stock reward to a user.

**Request Body**

```json
{
  "user_id": 12,
  "stock_symbol": "RELIANCE",
  "quantity": 5,
  "reward_reason": "REFERRAL",
  "idempotency_key": "550e8400-e29b-41d4-a716-446655440000",
  "rewarded_at": "2026-12-17T10:00:00Z"
}
```

**Successful Response – 201 Created**

```json
{
  "data": {
    "reward_id": 10,
    "user_id": 12,
    "stock_symbol": "RELIANCE",
    "quantity": 5,
    "reward_reason": "REFERRAL",
    "stock_price_inr": 1500,
    "total_value_inr": 7500
  }
}
```

**Possible Status Codes**

| Status | Description |
|---|---|
| 201 | Reward created successfully |
| 400 | Invalid request |
| 404 | User not found |
| 409 | Duplicate idempotency key |
| 500 | Internal server error |

### 4.3 Get Today's Stocks

**Endpoint**

```http
GET /api/v1/today-stocks/{userId}
```

Returns the total stock quantity rewarded to a user today, grouped by stock symbol.

**Example**

```http
GET /api/v1/today-stocks/12
```

**Successful Response – 200 OK**

```json
{
  "data": [
    {
      "stock_symbol": "RELIANCE",
      "quantity": 15
    }
  ]
}
```

### 4.4 Get Historical INR

**Endpoint**

```http
GET /api/v1/historical-inr/{userId}
```

Returns the historical INR valuation of stock rewards grouped by reward date.

**Example**

```http
GET /api/v1/historical-inr/12
```

**Successful Response – 200 OK**

```json
{
  "data": [
    {
      "date": "2026-12-15T00:00:00Z",
      "historical_value_inr": 7500
    }
  ]
}
```

The historical valuation uses the stock price recorded at the time of the reward.

### 4.5 Get Statistics

**Endpoint**

```http
GET /api/v1/stats/{userId}
```

Returns the user's daily reward summary and current portfolio valuation.

**Example**

```http
GET /api/v1/stats/12
```

**Successful Response – 200 OK**

```json
{
  "data": {
    "today_rewards": [
      {
        "stock_symbol": "RELIANCE",
        "total_quantity": 20
      }
    ],
    "portfolio_value_inr": 30000
  }
}
```

### 4.6 Get Portfolio

**Endpoint**

```http
GET /api/v1/portfolio/{userId}
```

Returns the user's current stock holdings and their current INR valuation.

**Example**

```http
GET /api/v1/portfolio/12
```

**Successful Response – 200 OK**

```json
{
  "data": [
    {
      "stock_symbol": "RELIANCE",
      "quantity": 20,
      "current_value_inr": 30000
    }
  ]
}
```

**Possible Status Codes for GET Endpoints**

| Status | Description |
|---|---|
| 200 | Data retrieved successfully |
| 400 | Invalid user ID |
| 404 | User not found, if existence is checked by the handler |
| 500 | Internal server error |

---

## 5. Database Schema and Relationships

Stocky uses PostgreSQL with six tables to manage users, rewards, ledger transactions, account balances, and stock prices.

### Database Tables

**1. users**

Stores user information.

| Column | Description |
|---|---|
| id | Primary key |
| name | User's name |
| email | Unique email address |
| phone_number | Unique phone number |
| created_at | Record creation timestamp |

**2. reward_events**

Stores stock reward events.

| Column | Description |
|---|---|
| id | Primary key |
| user_id | Foreign key referencing users |
| stock_symbol | Stock symbol |
| quantity | Rewarded stock quantity |
| reward_reason | Reason for the reward |
| idempotency_key | Unique request identifier |
| rewarded_at | Reward timestamp |
| created_at | Record creation timestamp |
| stock_price_inr | Stock price at reward time |

**3. ledger_accounts**

Stores financial and stock-related accounts.

| Column | Description |
|---|---|
| id | Primary key |
| account_name | Account name |
| account_type | ASSET, EXPENSE, or LIABILITY |
| asset_type | INR or STOCK |
| stock_symbol | Associated stock symbol, if applicable |
| user_id | Nullable foreign key referencing users |
| created_at | Record creation timestamp |

Examples:
- Bank Account
- Stock Inventory – RELIANCE
- Brokerage Expense
- STT Expense
- GST Expense
- User Holdings – RELIANCE

**4. ledger_transactions**

Groups related ledger operations.

| Column | Description |
|---|---|
| id | Primary key |
| transaction_type | Type of transaction |
| reward_event_id | Foreign key referencing reward_events |
| description | Transaction description |
| created_at | Record creation timestamp |

Transaction types include:
- STOCK_PURCHASE
- FEE_PAYMENT
- REWARD_ALLOCATION

**5. ledger_entries**

Stores individual debit and credit movements.

| Column | Description |
|---|---|
| id | Primary key |
| transaction_id | Foreign key referencing ledger_transactions |
| account_id | Foreign key referencing ledger_accounts |
| entry_type | DEBIT or CREDIT |
| amount_inr | INR amount |
| stock_quantity | Stock quantity |
| created_at | Record creation timestamp |

Each entry stores either an INR amount or a stock quantity.

**6. stock_prices**

Stores stock price observations.

| Column | Description |
|---|---|
| id | Primary key |
| stock_symbol | Stock symbol |
| price_inr | Stock price in INR |
| fetched_at | Time when the price was retrieved |
| created_at | Record creation timestamp |

### Database Indexes

The application uses the following indexes to improve query performance and maintain data consistency.

| Index | Table and Columns | Purpose |
|---|---|---|
| `unique_user_stock_holdings` | `ledger_accounts (user_id, stock_symbol)` | Ensures each user has only one stock-holdings account per stock symbol. |
| `idx_reward_events_user_rewarded_at` | `reward_events (user_id, rewarded_at DESC)` | Improves retrieval of a user's reward history. |
| `idx_ledger_entries_account_id` | `ledger_entries (account_id)` | Improves queries that retrieve ledger entries by account. |
| `idx_ledger_entries_transaction_id` | `ledger_entries (transaction_id)` | Improves retrieval of ledger entries belonging to a transaction. |
| `idx_stock_prices_symbol_latest` | `stock_prices (stock_symbol, fetched_at DESC, id DESC)` | Improves retrieval of the latest stock price for a symbol. |

The `unique_user_stock_holdings` index is a partial unique index. It applies only to records where `user_id` and `stock_symbol` are not NULL, and the account type is `LIABILITY` with asset type `STOCK`.

The stock price index uses `fetched_at DESC` to retrieve the newest price first and `id DESC` as a tie-breaker when multiple records have the same fetch timestamp.

### Database Relationships

| Parent Table | Child Table | Relationship |
|---|---|---|
| users | reward_events | One-to-many |
| users | ledger_accounts | One-to-many |
| reward_events | ledger_transactions | One-to-many, as allowed by the schema |
| ledger_transactions | ledger_entries | One-to-many |
| ledger_accounts | ledger_entries | One-to-many |

`stock_prices` is independent of the user and reward tables. It stores price history by stock symbol.

### Entity Relationship Diagram

```text
users
  |
  | 1:N
  v
reward_events
  |
  | 1:N
  v
ledger_transactions
  |
  | 1:N
  v
ledger_entries
  ^
  | N:1
  |
ledger_accounts
  |
  | N:1 (optional)
  |
users


stock_prices
  |
  | Independent price history
  |
  +---- stock_symbol
```

### Important Database Constraints

- Primary keys uniquely identify records.
- Foreign keys maintain relationships between tables.
- Email and phone number have UNIQUE constraints.
- Reward idempotency keys have a UNIQUE constraint.
- Stock quantity must be greater than zero.
- Stock price must be greater than zero.
- Ledger entries must contain either a positive INR amount or a positive stock quantity, not both.
- Account types and transaction types are restricted to supported values.
- A partial unique index prevents duplicate stock-holdings accounts for the same user and stock symbol.
- Indexes on reward events and ledger entries improve frequently used history and transaction queries.
- A composite stock-price index supports efficient retrieval of the latest price for each stock symbol.

---

## 6. Business Logic and Ledger Flow

Stocky uses a ledger-based approach to track stock purchases, fees, and user holdings.

For example, assume a user receives 5 RELIANCE shares.

- Stock price: ₹1,500
- Quantity: 5
- Total purchase value: ₹7,500

### Step 1: Stock Purchase

The system records the purchase of stocks.

- Stock Inventory: DEBIT 5 shares.
- Bank Account: CREDIT ₹7,500.

### Step 2: Reward Allocation

The purchased stocks are allocated to the user's holdings.

- Stock Inventory: CREDIT 5 shares.
- User Holdings: CREDIT 5 shares.

### Step 3: Fee Payment

The system calculates and records applicable charges.

For illustration, assume:

- Brokerage: 0.10% of purchase value.
- STT: 0.025% of purchase value.
- GST: 18% of brokerage.

These are illustrative assignment rates, not a representation of current official charges.

| Fee | Amount |
|---|---:|
| Brokerage | ₹7.50 |
| STT | ₹1.875 |
| GST | ₹1.35 |
| Total | ₹10.725 |

The corresponding expense and bank ledger entries are recorded.

The ledger is a simplified stock subledger that tracks INR amounts and stock quantities separately.

---

## 7. Edge Cases and Error Handling

The application considers the following edge cases.

| Scenario | Handling |
|---|---|
| User does not exist | Validate the user ID and return an appropriate error |
| Duplicate email | Prevented using a database UNIQUE constraint |
| Duplicate phone number | Prevented using a database UNIQUE constraint |
| Duplicate reward request | Prevented using an idempotency key |
| Invalid stock quantity | Request validation and database CHECK constraint |
| Invalid stock price | Reject non-positive prices |
| Stock price provider unavailable | Return an error instead of creating a reward with an invalid price |
| Database operation fails | Roll back the database transaction |
| Insufficient stock inventory | Validate available inventory before allocation |
| User has no holdings | Return an empty portfolio |
| Invalid user ID | Return HTTP 400 |
| Unknown stock symbol | Reject the request when the provider cannot validate the symbol |

### Idempotency

A unique idempotency key is used for reward creation.

If a client retries a request due to a network failure, the same key identifies the previously processed request and prevents duplicate reward allocation.

For production use, the application should return the original result for a repeated key and reject reuse of the same key with a different payload.

### Database Transaction Management

Reward creation involves multiple database operations:

1. Insert the reward event.
2. Create a ledger transaction.
3. Insert stock purchase entries.
4. Insert reward allocation entries.
5. Insert fee-related entries.

These database writes should execute inside one PostgreSQL transaction.

If any operation fails, the application performs a rollback to prevent partial updates.

External stock price retrieval is performed separately because an external API call cannot be rolled back by PostgreSQL.

---

## 8. Scalability and Performance Considerations

The following improvements can support increased traffic and data volume.

### API Scaling

The Go application is designed to be stateless at the HTTP layer. Multiple application instances can run behind a load balancer.

### Database Optimization

- Add indexes to frequently queried columns.
- Use PostgreSQL connection pooling.
- Optimize queries to avoid unnecessary full-table scans.
- Consider read replicas for read-heavy workloads.
- Consider date-based partitioning for large reward and ledger tables.

### Stock Price Caching

Stock prices can be cached using Redis to reduce repeated calls to an external price provider.

The cache should have a suitable TTL to prevent excessively stale valuations.

### Asynchronous Processing

Kafka or AWS SQS can be introduced for non-blocking background operations such as:
- Audit events.
- Notifications.
- Large-scale reward processing.
- Historical reporting.

### Monitoring

Production monitoring should include:
- API response latency.
- Request error rates.
- Database connection usage.
- External provider failures.
- Reward transaction failures.
- Ledger consistency checks.

---

## 9. Environment Configuration

Create a `.env` file in the project root.

```dotenv
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=your_postgres_password
DB_NAME=assignment
DB_SSLMODE=disable
```

A `.env.example` file should be committed to the repository with placeholder values.

Actual credentials must not be committed to GitHub.

---

## 10. Database Setup

### Step 1: Create PostgreSQL Database

```sql
CREATE DATABASE assignment;
```

### Step 2: Run the Migration

Execute the initial migration against a fresh database:

```bash
psql -U postgres -d assignment -f migrations/001_init.sql
```

The migration creates the six tables, database constraints, a partial unique index for user stock-holdings accounts, and indexes for reward-history, ledger-entry, and latest-stock-price queries.

If the tables already exist, do not execute this initial migration again without first handling the existing schema.

### Step 3: Configure Environment Variables

Update the `.env` file with the local PostgreSQL credentials.

---

## 11. Installation and Execution

### Prerequisites

- Go installed.
- PostgreSQL installed and running.
- Git installed.

### Install Dependencies

```bash
go mod download
```

### Run the Application

```bash
go run ./cmd/api
```

The server starts on the port configured through `APP_PORT`.

Default local URL:

```text
http://localhost:8080
```

---

## 12. Testing

### Go Package Verification

Run:

```bash
go test ./...
```

This command compiles all Go packages and executes any tests available in the project.

Currently, the packages compile successfully, but the output reports `[no test files]`. This means automated unit and integration tests have not yet been added. Therefore, this command currently verifies compilation rather than application behavior.

The API endpoints have been manually tested using the Postman collection described below.

### API Testing with Postman

The project includes a Postman collection covering all six API endpoints, including successful requests and failure scenarios.

**Postman Collection Location**

`postman/Stocky - Assignment.postman_collection.json`

Import this collection into Postman to execute the requests and inspect the saved response examples.

### Endpoints Covered

| Method | Endpoint | Description |
|---|---|---|
| POST | `/api/v1/users` | Create a user |
| POST | `/api/v1/reward` | Create a stock reward |
| GET | `/api/v1/today-stocks/:userId` | Get today's rewarded stocks |
| GET | `/api/v1/historical-inr/:userId` | Get historical reward value |
| GET | `/api/v1/stats/:userId` | Get user statistics |
| GET | `/api/v1/portfolio/:userId` | Get portfolio holdings |

### Test Scenarios

- Successful user creation.
- Missing required fields.
- Duplicate email or phone number.
- Successful stock reward creation.
- Duplicate idempotency key.
- Invalid reward fields and quantities.
- Nonexistent user.
- Unsupported stock symbol.
- Invalid user ID.
- User without rewards or holdings.
- Historical INR valuation.
- Statistics and portfolio retrieval.

### Example API Testing Sequence

1. Create a user.
2. Create a stock reward for that user.
3. Retrieve today's stock rewards.
4. Retrieve historical INR valuation.
5. Retrieve user statistics.
6. Retrieve the current portfolio.

This sequence demonstrates the main application workflow.

---

## 13. Future Improvements

Potential future enhancements include:

- Automated unit and integration tests.
- Swagger/OpenAPI documentation.
- Redis-based stock price caching.
- Background reward processing with Kafka or SQS.
- Improved transaction reconciliation.
- Rate limiting and request monitoring.
- Docker-based deployment.
- Kubernetes-based orchestration.
- Role-based access control and authentication, if required by the product.

---

## 14. Conclusion

Stocky demonstrates a Go-based backend system for managing stock rewards using Hexagonal Architecture, PostgreSQL, REST APIs, and ledger-based transaction tracking.

The design separates business logic from infrastructure, supports idempotent reward processing, maintains historical stock prices, and provides portfolio and reward reporting APIs.

The application is structured to be maintainable and extensible while providing a foundation for future scalability and production-readiness improvements.