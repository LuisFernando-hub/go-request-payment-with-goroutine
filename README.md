# Go Payment Gateway Simulator

A simple high-performance payment processing simulator built with Go.
This project demonstrates core backend concepts such as concurrency, worker pools, channels, and load handling — inspired by real-world payment systems like Stripe and Pagar.me.

---

## 🚀 Features

* REST API for creating payments
* In-memory payment queue using Go channels
* Worker pool for concurrent processing
* Simulated payment processing delay
* Real-time logging of workers
* Simple architecture for learning Go concurrency

---

## 🧠 Key Concepts Learned

This project focuses on:

* Goroutines
* Channels
* Worker Pool Pattern
* Concurrency in Go
* In-memory data handling
* Basic API design in Go

---

## 📦 Architecture

```
Client
  |
  | POST /payment
  v
Go API (net/http)
  |
  |--> Payment Queue (Channel)
              |
              v
     Worker Pool (Goroutines)
              |
              v
     Payment Processing (Simulated)
```

---

## 🛠️ Tech Stack

* Go (Golang)
* net/http standard library
* In-memory storage (map)
* Goroutines & Channels

---

## 📡 API Endpoints

### Create Payment

```http
POST /payment
```

#### Request Body:

```json
{
  "id": "pay_1",
  "amount": 1000,
  "customer": "Luis"
}
```

#### Response:

```json
{
  "id": "pay_1",
  "amount": 1000,
  "customer": "Luis",
  "status": "processing"
}
```

---

## ⚙️ How It Works

1. A payment request is received via API
2. The payment is sent to an in-memory queue (channel)
3. Workers consume the queue concurrently
4. Each worker simulates processing time
5. Payment status is updated to "paid"

---

## 🧪 Running the Project

```bash
go run cmd/api/main.go
```

---

## 📊 Load Testing

You can simulate load using tools like:

```bash
hey -n 10000 -c 100 http://localhost:8080/payment
```

This helps you observe:

* Requests per second (RPS)
* Worker concurrency
* Queue behavior under pressure

---

## 📌 Future Improvements

* Add PostgreSQL persistence
* Add Redis queue
* Add WebSocket real-time dashboard
* Add payment status endpoint
* Add metrics endpoint (/metrics)
* Add failure simulation

---

## 🎯 Goal

This project is not production-ready.
It is designed for learning Go concurrency and understanding how high-performance payment systems work internally.

---

## 🧑‍💻 Author

Built by a developer learning Go by recreating real-world backend systems.
