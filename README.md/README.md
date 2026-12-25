# Stationery Shop Inventory and Sales Management API

A RESTful backend API built with **Go (Golang)** to manage stationery shop products, inventory, stock adjustments, and sales transactions.

This project simulates the backend operations of a stationery shop in Ethiopia, using Ethiopian Birr (ETB) as its currency.

## Project Overview

The Stationery Shop Inventory and Sales Management API is designed to simplify everyday shop operations by providing endpoints for managing products, monitoring stock levels, and processing customer sales.

The application currently uses in-memory storage and is being developed as a practical backend development capstone project.

## Features

### Product Management

- Create new products.
- Retrieve all products.
- Retrieve individual products by ID.
- Update existing product information.

### Inventory Management

- Add new stock.
- Record stock reductions and adjustments.
- Track inventory changes.
- Identify products with low stock.
- Prevent negative inventory quantities.

### Sales Management

- Create sales transactions.
- Support multiple products in a single sale.
- Calculate individual item subtotals.
- Calculate total sale amounts.
- Automatically reduce inventory after successful sales.
- Validate product availability before processing sales.
- Prevent overselling, including duplicate product entries.

## Technology Stack

| Technology           | Purpose                      |
| -------------------- | ---------------------------- |
| Go (Golang)          | Backend programming language |
| net/http             | HTTP server and routing      |
| encoding/json        | JSON encoding and decoding   |
| Go Maps and Slices   | In-memory data storage       |
| Postman / PowerShell | API testing                  |
| Git and GitHub       | Version control              |

## Project Structure

```text
stationery-inventory/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── models/
│   │   └── models.go
│   │
│   ├── store/
│   │   └── store.go
│   │
│   └── handlers/
│       ├── health.go
│       ├── product.go
│       ├── inventory.go
│       └── sale.go
│
├── go.mod
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.22 or later
- Git
- Postman or PowerShell (for API testing)

### 1. Clone the repository

```bash
git clone YOUR_GITHUB_REPOSITORY_URL
```

### 2. Navigate to the project directory

```bash
cd stationery-inventory
```

### 3. Install dependencies

```bash
go mod tidy
```

### 4. Run the application

```bash
go run ./cmd/api
```

The server will start at:

```text
http://localhost:8080
```

## API Endpoints

Base URL: `http://localhost:8080`

| Method | Endpoint                 | Description                 |
| ------ | ------------------------ | --------------------------- |
| GET    | `/health`                | Check API status            |
| POST   | `/products`              | Create a product            |
| GET    | `/products`              | Retrieve all products       |
| GET    | `/products/{id}`         | Retrieve a product by ID    |
| PUT    | `/products/{id}`         | Update a product            |
| POST   | `/inventory/adjustments` | Adjust stock quantities     |
| GET    | `/inventory/low-stock`   | Retrieve low-stock products |
| POST   | `/sales`                 | Create a sales transaction  |

## Example API Requests

### Create a Product

**POST** `/products`

Request body:

```json
{
  "name": "Exercise Notebook",
  "category": "Notebooks",
  "price_cents": 4500,
  "stock_quantity": 100,
  "low_stock_threshold": 10
}
```

### Create a Sales Transaction

**POST** `/sales`

Request body:

```json
{
  "items": [
    {
      "product_id": 1,
      "quantity": 3
    },
    {
      "product_id": 2,
      "quantity": 5
    }
  ]
}
```

The API calculates the sale total and updates the corresponding product stock quantities after successful validation.

## Business Rules

- Product prices must be represented in cents to avoid floating-point calculation errors.
- Product quantities cannot be negative.
- Sale quantities must be greater than zero.
- Products must exist before they can be sold.
- Sales cannot exceed available stock.
- Sale totals are calculated automatically.
- Stock is reduced after a valid sale.
- A sale must contain at least one item.

## Error Handling

The API uses HTTP status codes to communicate request results.

| Status Code | Description                                   |
| ----------- | --------------------------------------------- |
| 200         | Successful request                            |
| 201         | Resource created                              |
| 400         | Invalid request                               |
| 404         | Resource not found                            |
| 405         | Method not allowed                            |
| 409         | Business conflict, such as insufficient stock |

## Testing

Run the following command to check the project:

```bash
go test ./...
```

API endpoints can also be tested using Postman or PowerShell.

## Current Limitations

- Data is stored in memory and is lost when the server restarts.
- PostgreSQL database integration has not yet been implemented.
- Authentication and authorization are not currently included.
- Automated business-logic tests are planned.

## Future Improvements

- Integrate PostgreSQL for persistent data storage.
- Implement a service and repository architecture.
- Add automated unit and integration tests.
- Implement sales history and reporting.
- Add pagination and product search.
- Introduce authentication and role-based access control.
- Improve concurrent transaction handling.

## Learning Objectives

This project is part of my practical journey toward becoming a Go Backend Developer.

Through this project, I am developing practical skills in:

- Go programming and struct design.
- RESTful API development.
- HTTP methods and status codes.
- JSON request and response handling.
- Business logic implementation.
- Inventory and sales management.
- Data validation and error handling.
- Git and GitHub workflows.

## Author

**Havana Daniel**

Aspiring Backend Developer | Go (Golang)

GitHub: [Your GitHub Profile](https://github.com/341t5u)

---

_This project is actively being developed as a learning capstone, with a focus on building practical backend development skills using Go._
