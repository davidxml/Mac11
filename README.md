# Mac11

A Go-based microservices subscription tracker that separates application logic and notification processing into independent services.

It uses **Apache Kafka** for asynchronous communication between services and **Redis** for preventing duplicate email notifications and supporting reliable processing across multiple server instances.

Mac11 is an evolution of the original Mc11 subscription tracker, rebuilt to explore distributed backend architecture and microservices.

## Architecture

Mac11 separates subscription management from notification processing. Instead of handling everything in one application, services communicate through Kafka events.

```text
                 ┌──────────────────────┐
                 │        Client        │
                 └──────────┬───────────┘
                            │ HTTP
                            ▼
                 ┌──────────────────────┐
                 │     Core Service     │
                 │       Go / Gin       │
                 │                      │
                 │  Subscription API    │
                 │  Subscription Logic  │
                 └──────────┬───────────┘
                            │
                            ▼
                 ┌──────────────────────┐
                 │    Apache Kafka      │
                 │                      │
                 │ subscription-lifecycle
                 └──────────┬───────────┘
                            │
                            ▼
                 ┌──────────────────────┐
                 │ Notification Service │
                 │         Go           │
                 │                      │
                 │   Kafka Consumer     │
                 │   Email Processing   │
                 └──────────┬───────────┘
                            │
                            ▼
                 ┌──────────────────────┐
                 │        Redis         │
                 │                      │
                 │ Event Deduplication  │
                 └──────────────────────┘
```

### How It Works

1. A client interacts with the Core Service through its REST API.
2. The Core Service manages subscription data and publishes relevant events to Kafka.
3. The Notification Service consumes these events independently.
4. Before processing a notification, Redis is used to check whether the event has already been processed.
5. The notification service processes the event and sends the corresponding email.

This allows notification processing to happen independently of subscription management.

## Key Features

- **Microservices Architecture:** Separates subscription management and notification processing into independent Go services.
- **Asynchronous Messaging:** Uses Apache Kafka to exchange events without requiring services to communicate synchronously.
- **Duplicate Prevention:** Uses Redis to track processed events and prevent duplicate email notifications.
- **Multi-Instance Processing:** Uses shared Redis state to coordinate duplicate prevention across multiple instances of the notification service.
- **Containerized Infrastructure:** Uses Docker Compose to run Kafka, Redis, and MongoDB locally.

## Project Structure

```text
├── cmd
│   ├── core-service
│   │   └── main.go
│   └── notification-service
│       └── main.go
├── docker-compose.yml
├── Dockerfile
├── go.mod
├── go.sum
├── internal
│   ├── config
│   │   └── config.go
│   ├── database
│   │   ├── mongo.go
│   │   └── redis.go
│   ├── handlers
│   │   ├── auth_handler.go
│   │   └── subscription_handler.go
│   ├── kafka
│   │   ├── consumer.go
│   │   └── producer.go
│   ├── middleware
│   │   └── auth_middleware.go
│   ├── models
│   │   ├── event.go
│   │   ├── subscription.go
│   │   └── user.go
│   ├── repository
│   │   ├── subscription_repo.go
│   │   └── user_repo.go
│   └── services
│       ├── auth_service.go
│       ├── email_service.go
│       └── subscription_service.go
├── LICENSE
├── mac11_context.txt
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.22+
- Docker
- Docker Compose

### 1. Clone the Repository

```bash
git clone https://github.com/davidxml/Mac11.git
cd Mac11
```

### 2. Initialize Dependencies

Each service has its own Go module. Install their dependencies:

```bash
cd core-service
go mod tidy
cd ..

cd notification-service
go mod tidy
cd ..
```

If the workspace has not already been initialized:

```bash
go work init ./core-service ./notification-service
```

### 3. Start Infrastructure

Start Kafka, Redis, and MongoDB using Docker Compose:

```bash
docker compose up -d
```

Ensure the required Kafka topic and service configurations are available before starting the applications.

### 4. Run the Services

Open separate terminals.

**Terminal 1 — Core Service**

```bash
cd core-service
go run .
```

**Terminal 2 — Notification Service**

```bash
cd notification-service
go run .
```

Both services should now be running independently and communicating through Kafka.
