# Noxtag Post Service

A production-grade microservice for managing posts with features like text content, images, polls, upvotes/downvotes, and categorization by tags.

## Features

- Create posts with various content types (text, images, polls)
- Upvote/downvote functionality
- Tag-based categorization (photography, cooking, editing, etc.)
- RESTful API with Swagger documentation
- PostgreSQL database for persistence

## Project Structure

```
noxtag/
├── cmd/                    # Application entry points
├── internal/               # Private application code
│   ├── api/                # API handlers and middleware
│   ├── config/             # Configuration management
│   ├── db/                 # Database migrations and connection
│   ├── models/             # Data models
│   ├── repository/         # Data access layer
│   └── service/            # Business logic
└── pkg/                    # Public libraries that can be used by other services
    └── utils/              # Utility functions
```

## Prerequisites

- Go 1.21+
- PostgreSQL 14+
- Docker (optional, for containerization)

## Getting Started

1. Clone the repository
2. Set up the environment variables (see `.env.example`)
3. Run database migrations
4. Start the service

## API Documentation

API documentation is available via Swagger UI at `/swagger/index.html` when the service is running.
