# Inventory Management System

Simple full-stack inventory management application built with:

- Golang
- Serverless-ready backend structure
- React + TypeScript

The goal of this project was to keep the implementation clean, simple, and easy to understand.

---

# Project Structure

```text
inventory-management-system/
  backend/
  frontend/
```

---

# Tech Stack

## Backend

- Golang
- REST API
- AWS Lambda compatible structure
- In-memory storage

## Frontend

- React
- TypeScript
- Vite
- CSS

---

# Features

- Create product
- List products
- Update product
- Delete product
- Search by product name
- Sort by quantity

---

# Run Backend

```bash
cd backend
go mod tidy
go run cmd/main.go
```

Backend runs on:

```text
http://localhost:8080
```

---

# Run Frontend

```bash
cd frontend
npm install
npm run dev
```

Frontend runs on:

```text
http://localhost:5173
```

---

# API Endpoints

| Method | Endpoint |
|---|---|
| GET | /products |
| POST | /products |
| PUT | /products/{id} |
| DELETE | /products/{id} |

---

# Filtering And Sorting

```http
GET /products?name=lap
GET /products?sort=quantity
```

---

# Architecture

```text
Handler -> Service -> Store
```

## Responsibilities

- Handler → request handling and routing
- Service → business logic
- Store → in-memory data storage

---

# Notes

- The application uses in-memory storage for simplicity.
- The backend structure is designed to support AWS Lambda deployment.
- In production, the storage layer can be replaced with DynamoDB.