# Authentication & Payment Microservices Platform

A complete microservices-based platform for authentication, product management, order processing, and payment handling built with Go.

## 📋 Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Services](#services)
- [Tech Stack](#tech-stack)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Running the Services](#running-the-services)
- [API Documentation](#api-documentation)
- [Event Flow](#event-flow)
- [Testing](#testing)
- [Deployment](#deployment)
- [Security](#security)
- [Contributing](#contributing)
- [License](#license)

---

## 🎯 Overview

This project is a microservices-based platform that provides:

- **User Authentication & Authorization** with JWT tokens
- **Product Management** with inventory tracking
- **Order Processing** with event-driven architecture
- **Payment Processing** with automatic event propagation

The system uses RabbitMQ for event-driven communication between services and ElasticSearch for search capabilities.

---

## 🏗️ Architecture
┌─────────────────────────────────────────────────────────────────────────────┐
│ API Gateway │
│ (Optional) │
└─────────────────────────────────────────────────────────────────────────────┘
│ │ │
▼ ▼ ▼
┌─────────────────┐ ┌─────────────────┐ ┌─────────────────┐
│ Auth Service │ │ Product Service │ │ Payment Service │
│ Port: 8080 │ │ Port: 8081 │ │ Port: 8082 │
│ │ │ │ │ │
│ - Register │ │ - Products │ │ - Process │
│ - Login │ │ - Orders │ │ Payment │
│ - Verify Email │ │ - Search (ES) │ │ - Refunds │
│ - JWT Tokens │ │ - Inventory │ │ - Transactions │
└─────────────────┘ └─────────────────┘ └─────────────────┘
│ │ │
└────────────────────┼────────────────────┘
│
▼
┌───────────────────────────┐
│ RabbitMQ │
│ - Events Bus │
└───────────────────────────┘
│
▼
┌───────────────────────────┐
│ ElasticSearch │
│ - Search & Analytics │
└───────────────────────────┘


---

## 🚀 Services

### 1. Authentication Service (Port: 8080)

**Purpose**: User management and authentication

**Features**:
- User registration with email verification
- User login with JWT token generation
- Email verification with OTP
- Password reset with OTP
- JWT token validation and refresh
- Session management
- User profile management

**Endpoints**:

POST /api/v1/auth/register - Register new user
POST /api/v1/auth/verify - Verify email with OTP
POST /api/v1/auth/resend-otp - Resend verification OTP
POST /api/v1/auth/login - Login user
POST /api/v1/auth/validate - Validate JWT token
POST /api/v1/auth/refresh - Refresh JWT token
POST /api/v1/auth/forgot-password - Request password reset
PUT /api/v1/auth/reset-password - Reset password with OTP
POST /api/v1/logout - Logout user
GET /api/v1/profile - Get user profile
PUT /api/v1/profile - Update user profile

text

### 2. Product Service (Port: 8081)

**Purpose**: Product and order management

**Features**:
- Product CRUD operations
- Inventory management
- Order creation and tracking
- Order status management
- ElasticSearch integration for search
- Event publishing for order events

**Endpoints**:
Product Endpoints:
POST /api/v1/products - Create product
GET /api/v1/products - Get all products
GET /api/v1/products/:id - Get product by ID
PUT /api/v1/products/:id - Update product
DELETE /api/v1/products/:id - Delete product

Order Endpoints:
POST /api/v1/orders - Create order
GET /api/v1/orders - Get user orders
GET /api/v1/orders/:id - Get order by ID
PUT /api/v1/orders/:id/status - Update order status

Search Endpoints:
GET /api/v1/search/products - Search products
GET /api/v1/search/orders - Search orders

text

### 3. Payment Service (Port: 8082)

**Purpose**: Payment processing and transaction management

**Features**:
- Payment creation and processing
- Transaction management
- Refund handling
- Automatic payment creation from order events
- Payment status tracking

**Endpoints**:
POST /api/v1/payments - Create payment
GET /api/v1/payments - Get user payments
GET /api/v1/payments/:id - Get payment by ID
PUT /api/v1/payments/:id/process - Process payment
POST /api/v1/payments/:id/refund - Refund payment

text

---

## 💻 Tech Stack

### Core Technologies
- **Go 1.25.0**: Main programming language
- **Gin Gonic**: HTTP web framework
- **SQLite**: Database for each service
- **JWT**: Authentication tokens
- **bcrypt**: Password hashing

### Communication
- **RabbitMQ**: Event-driven communication between services
- **REST API**: Synchronous communication

### Search & Analytics
- **ElasticSearch**: Search and indexing capabilities

### Development Tools
- **Air**: Hot reload for development
- **Docker**: Containerization
- **Make**: Build automation

---

## 📦 Prerequisites

```bash
# Required software
- Go 1.25.0 or higher
- SQLite3
- RabbitMQ
- ElasticSearch
- Make (optional)

# Install Go dependencies
go version  # Ensure Go is installed

# Install RabbitMQ (without sudo)
# Option 1: Download from official site
wget https://github.com/rabbitmq/rabbitmq-server/releases/download/v3.12.6/rabbitmq-server-generic-unix-3.12.6.tar.xz
tar -xf rabbitmq-server-generic-unix-3.12.6.tar.xz
mv rabbitmq_server-3.12.6 ~/rabbitmq
~/rabbitmq/sbin/rabbitmq-server -detached

# Option 2: Using Docker
docker run -d --name rabbitmq -p 5672:5672 -p 15672:15672 rabbitmq:management

# Install ElasticSearch
wget https://artifacts.elastic.co/downloads/elasticsearch/elasticsearch-8.12.2-linux-x86_64.tar.gz
tar -xzf elasticsearch-8.12.2-linux-x86_64.tar.gz
mv elasticsearch-8.12.2 ~/elasticsearch
~/elasticsearch/bin/elasticsearch -d
🔧 Installation
Clone the Repository
bash
git clone https://github.com/yourusername/go-backend.git
cd go-backend
Set Up Shared Module
bash
# Create shared module
cd shared
go mod init shared
go mod tidy
cd ..
Set Up Each Service
bash
# Auth Service
cd auth_service
go mod download
go mod tidy
cd ..

# Product Service
cd product_service
go mod download
go mod tidy
cd ..

# Payment Service
cd payment_service
go mod download
go mod tidy
cd ..
⚙️ Configuration
Environment Variables
Auth Service (.env)
env
PORT=8080
APP_ENV=local
DB_PATH=./auth.db

JWT_SECRET=your-super-secret-key-change-in-production
JWT_ACCESS_EXPIRY=24h
JWT_REFRESH_EXPIRY=168h
JWT_ISSUER=auth-microservice

# Mailtrap Configuration (for email)
MAILTRAP_API_KEY=your-mailtrap-api-key
MAILTRAP_FROM_EMAIL=hello@demomailtrap.co
MAILTRAP_FROM_NAME=Auth Service

# RabbitMQ
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USERNAME=guest
RABBITMQ_PASSWORD=guest
Product Service (.env)
env
PORT=8081
APP_ENV=local
DB_PATH=./products.db

AUTH_SERVICE_URL=http://localhost:8080

JWT_SECRET=your-super-secret-key-change-in-production
JWT_ACCESS_EXPIRY=24h
JWT_REFRESH_EXPIRY=168h
JWT_ISSUER=product-microservice

# RabbitMQ
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USERNAME=guest
RABBITMQ_PASSWORD=guest

# ElasticSearch
ELASTICSEARCH_HOST=localhost:9200
Payment Service (.env)
env
PORT=8082
APP_ENV=local
DB_PATH=./payments.db

AUTH_SERVICE_URL=http://localhost:8080

JWT_SECRET=your-super-secret-key-change-in-production
JWT_ACCESS_EXPIRY=24h
JWT_REFRESH_EXPIRY=168h
JWT_ISSUER=payment-microservice

# RabbitMQ
RABBITMQ_HOST=localhost
RABBITMQ_PORT=5672
RABBITMQ_USERNAME=guest
RABBITMQ_PASSWORD=guest
🚀 Running the Services
Start Infrastructure Services
bash
# Start RabbitMQ
cd ~
~/rabbitmq/sbin/rabbitmq-server -detached

# Start ElasticSearch
~/elasticsearch/bin/elasticsearch -d

# Or using Docker
docker-compose up -d
Start Application Services
Terminal 1 - Auth Service
bash
cd auth_service
go run cmd/api/main.go
Terminal 2 - Product Service
bash
cd product_service
go run cmd/api/main.go
Terminal 3 - Payment Service
bash
cd payment_service
go run cmd/api/main.go
Using Make Commands
bash
# Start all services
make run-all

# Or individually
make run-auth
make run-product
make run-payment
📡 Event Flow
User Registration Flow
text
1. User registers → Auth Service
2. Auth Service saves user → Database
3. Auth Service publishes user.registered → RabbitMQ
4. Email sent with OTP → User's email
Order Creation Flow
text
1. User creates order → Product Service
2. Product Service saves order → Database
3. Product Service publishes order.created → RabbitMQ
4. Payment Service listens → Auto-creates payment
5. Payment Service publishes payment.created → RabbitMQ
Payment Processing Flow
text
1. User processes payment → Payment Service
2. Payment Service updates payment status → Database
3. Payment Service publishes payment.processed → RabbitMQ
4. Product Service listens → Updates order status to "paid"
5. Product Service updates inventory → Database
🧪 Testing
Run All Tests
bash
# Run all tests
go test -v ./...

# Run tests with coverage
go test -cover ./...

# Run integration tests
go test -v ./internal/test -run TestIntegration

# Run vulnerability tests
go test -v ./internal/test -run TestVulnerability

# Run penetration tests
go test -v ./internal/test -run TestPenetration

# Run benchmarks
go test -bench=. ./internal/services
Test Coverage Report
bash
# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
Load Testing
bash
# Install vegeta for load testing
go install github.com/tsenart/vegeta@latest

# Run load test
echo "GET http://localhost:8080/health" | vegeta attack -rate=100 -duration=10s | vegeta report
🐳 Deployment
Docker Deployment
bash
# Build Docker images
docker build -t auth-service ./auth_service
docker build -t product-service ./product_service
docker build -t payment-service ./payment_service

# Run with Docker Compose
docker-compose up -d
Docker Compose Example
yaml
version: '3.8'

services:
  rabbitmq:
    image: rabbitmq:management
    ports:
      - "5672:5672"
      - "15672:15672"
    environment:
      - RABBITMQ_DEFAULT_USER=guest
      - RABBITMQ_DEFAULT_PASS=guest

  elasticsearch:
    image: elasticsearch:8.12.2
    environment:
      - discovery.type=single-node
    ports:
      - "9200:9200"

  auth-service:
    build: ./auth_service
    ports:
      - "8080:8080"
    depends_on:
      - rabbitmq
    environment:
      - RABBITMQ_HOST=rabbitmq

  product-service:
    build: ./product_service
    ports:
      - "8081:8081"
    depends_on:
      - rabbitmq
      - elasticsearch
    environment:
      - RABBITMQ_HOST=rabbitmq
      - ELASTICSEARCH_HOST=elasticsearch:9200

  payment-service:
    build: ./payment_service
    ports:
      - "8082:8082"
    depends_on:
      - rabbitmq
    environment:
      - RABBITMQ_HOST=rabbitmq
🔒 Security
Security Features Implemented
Authentication

JWT-based authentication

Token expiration and refresh

Secure password hashing (bcrypt)

Authorization

Role-based access control

Protected endpoints with middleware

Token validation on each request

Data Security

Password hashing with bcrypt

SQL injection prevention

Input validation and sanitization

Communication Security

JWT token validation

Event validation

Secure service communication

Security Headers

X-Content-Type-Options: nosniff

X-Frame-Options: DENY

X-XSS-Protection: 1; mode=block

Security Testing
bash
# Run security tests
go test -v ./internal/security

# Run penetration tests
go test -v ./internal/test -run TestPenetration

# Check for vulnerabilities
go mod verify
go vet ./...
📊 Monitoring & Logging
Health Checks
bash
# Check service health
curl http://localhost:8080/health
curl http://localhost:8081/health
curl http://localhost:8082/health

# Check RabbitMQ
http://localhost:15672

# Check ElasticSearch
http://localhost:9200
🤝 Contributing
Fork the repository

Create your feature branch (git checkout -b feature/AmazingFeature)

Commit your changes (git commit -m 'Add some AmazingFeature')

Push to the branch (git push origin feature/AmazingFeature)

Open a Pull Request

Development Guidelines
Follow Go best practices

Write tests for new features

Update documentation

Ensure all tests pass

Follow the existing code style

📚 API Documentation
Authentication Service
Register User
bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "user@example.com",
    "password": "TestPass123!",
    "first_name": "John",
    "last_name": "Doe"
  }'
Login
bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "username": "user@example.com",
    "password": "TestPass123!"
  }'
Get Profile
bash
curl -X GET http://localhost:8080/api/v1/profile \
  -H "Authorization: Bearer YOUR_TOKEN"
Product Service
Create Product
bash
curl -X POST http://localhost:8081/api/v1/products \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Laptop",
    "description": "High performance laptop",
    "price": 999.99,
    "quantity": 10
  }'
Create Order
bash
curl -X POST http://localhost:8081/api/v1/orders \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "items": [
      {"product_id": 1, "quantity": 2}
    ]
  }'
Payment Service
Process Payment
bash
curl -X PUT http://localhost:8082/api/v1/payments/PAYMENT_ID/process \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "transaction_id": "txn_123456",
    "status": "completed"
  }'
🛠️ Troubleshooting
Common Issues
RabbitMQ Connection Failed
bash
# Check if RabbitMQ is running
ps aux | grep rabbitmq

# Start RabbitMQ
~/rabbitmq/sbin/rabbitmq-server -detached

# Check logs
~/rabbitmq/sbin/rabbitmqctl status
ElasticSearch Connection Failed
bash
# Check if ElasticSearch is running
curl http://localhost:9200

# Start ElasticSearch
~/elasticsearch/bin/elasticsearch -d

# Check logs
tail -f ~/elasticsearch/logs/elasticsearch.log
Database Issues
bash
# Check database file
ls -la auth.db products.db payments.db

# Reset database
rm -f *.db
# Services will recreate databases on restart
📄 License
This project is licensed under the MIT License - see the LICENSE file for details.

🙏 Acknowledgments
Gin - Web framework

RabbitMQ - Message broker

ElasticSearch - Search engine

JWT - JSON Web Tokens

Mailtrap - Email testing

📞 Support
For support, email joekolakab@gmail.com or create an issue in the repository.

Built with ❤️ using Go

text
