# CommerceCore — E-Commerce Backend API

<p align="center">
  <strong>A Scalable, Secure & Production-Oriented E-Commerce REST API Built with Go</strong>
</p>

<p align="center">
  <img src="https://img.shields.io/badge/Go-1.24+-00ADD8?style=for-the-badge&logo=go&logoColor=white" alt="Go"/>
  <img src="https://img.shields.io/badge/Echo-Framework-black?style=for-the-badge" alt="Echo"/>
  <img src="https://img.shields.io/badge/PostgreSQL-Database-4169E1?style=for-the-badge&logo=postgresql&logoColor=white" alt="PostgreSQL"/>
  <img src="https://img.shields.io/badge/GORM-ORM-00ADD8?style=for-the-badge" alt="GORM"/>
  <img src="https://img.shields.io/badge/Redis-Cache-DC382D?style=for-the-badge&logo=redis&logoColor=white" alt="Redis"/>
  <img src="https://img.shields.io/badge/Docker-Containerized-2496ED?style=for-the-badge&logo=docker&logoColor=white" alt="Docker"/>
</p>

<p align="center">
  <a href="#-overview">Overview</a> •
  <a href="#-features">Features</a> •
  <a href="#-architecture">Architecture</a> •
  <a href="#-installation">Installation</a> •
  <a href="#-api-documentation">API Documentation</a> •
  <a href="#-testing">Testing</a>
</p>

---

## 📖 Overview

**CommerceCore** is a comprehensive E-Commerce Backend REST API designed to support modern online shopping platforms.

Built with **Golang, Echo Framework, PostgreSQL, GORM, and Redis**, this project demonstrates practical backend engineering concepts, including modular architecture, secure authentication, database transaction management, inventory control, payment processing, caching, and API performance optimization.

The system supports multiple user roles, product and category management, shopping carts, wishlists, order processing, payment integration, shipping management, and administrative operations.

The primary goal is to build a maintainable, secure, and scalable backend foundation that can power real-world e-commerce applications.

## ✨ Features

### 🔐 Authentication & Authorization

- User registration and login.
- Secure password hashing.
- JWT-based authentication.
- Access and refresh token management.
- Refresh token rotation and revocation.
- Email verification.
- Forgot and reset password functionality.
- Role-Based Access Control (RBAC).
- Permission-based authorization.
- Secure user session management.

### 👤 User Management

- Customer profile management.
- User account updates.
- Account status management.
- Multiple shipping addresses.
- User administration.
- Account deletion workflow.

### 📦 Product Management

- Product CRUD operations.
- Category management.
- Hierarchical product categories.
- Brand management.
- Product variants and SKU management.
- Product image management.
- Product search and filtering.
- Price range filtering.
- Featured products.
- New arrivals.
- Related products.
- Pagination and sorting.

### 📊 Inventory Management

- Real-time inventory tracking.
- Variant-level stock management.
- Stock adjustments.
- Inventory movement history.
- Stock availability validation.
- Inventory reservation and release.
- Transaction-safe stock updates.
- Protection against overselling.

### 🛒 Shopping Cart & Wishlist

- Customer shopping carts.
- Add and remove cart items.
- Update product quantities.
- Automatic cart total calculation.
- Product availability validation.
- Customer wishlists.

### 🎟️ Coupon & Discount Management

- Coupon creation and management.
- Percentage-based discounts.
- Fixed-amount discounts.
- Coupon expiration.
- Minimum order amount validation.
- Usage limits.
- Coupon validation during checkout.

### 📋 Order Management

- Secure checkout workflow.
- Transactional order creation.
- Unique order number generation.
- Order item snapshots.
- Customer order history.
- Order status tracking.
- Order cancellation.
- Order status history.
- Checkout idempotency protection.

### 💳 Payment Integration

- Payment provider abstraction.
- Stripe payment integration.
- Payment intent creation.
- Secure webhook verification.
- Idempotent webhook processing.
- Payment status management.
- Refund processing.
- Payment transaction history.

### 🚚 Shipping Management

- Shipping method management.
- Shipping cost calculation.
- Shipping address validation.
- Shipment creation.
- Tracking number management.
- Shipment status tracking.

### ⭐ Reviews & Ratings

- Product reviews.
- Product ratings.
- Verified purchase restrictions.
- Review management.
- Review moderation.

### ⚡ Performance & Caching

- Redis-based caching.
- Product caching.
- Category caching.
- Cache invalidation.
- Database connection pooling.
- Optimized database queries.
- Pagination.
- Database indexing.

### 🛡️ Security

- JWT authentication.
- Role-based authorization.
- Password hashing.
- Request validation.
- Rate limiting.
- CORS configuration.
- SQL injection protection.
- Secure webhook verification.
- Centralized error handling.
- Sensitive information protection.

### 📈 Administration & Analytics

- Administrative dashboard.
- User management.
- Product management.
- Order management.
- Sales analytics.
- Revenue reporting.
- Top-selling products.
- Recent orders.

---

## 🛠️ Technology Stack

| Technology     | Purpose                       |
| -------------- | ----------------------------- |
| Go (Golang)    | Backend programming language  |
| Echo           | HTTP web framework            |
| PostgreSQL     | Relational database           |
| GORM           | ORM and database operations   |
| Redis          | Caching and rate limiting     |
| JWT            | Authentication                |
| bcrypt         | Password hashing              |
| UUID           | Unique identifiers            |
| Viper          | Configuration management      |
| Zap            | Structured logging            |
| Validator      | Request validation            |
| Swagger        | API documentation             |
| golang-migrate | Database migrations           |
| Docker         | Containerization              |
| Docker Compose | Local development environment |
| Testify        | Testing utilities             |
| GitHub Actions | CI/CD automation              |

---

## 🏗️ Architecture

CommerceCore follows a **Modular Monolithic Architecture** with layered separation of responsibilities.

Each business module maintains its own handlers, services, repositories, models, DTOs, and routes.

### Architecture Overview

```mermaid
flowchart TD
    A[Client / Frontend] --> B[Echo HTTP Server]
    B --> C[Middleware Layer]
    C --> D[Routes and Handlers]
    D --> E[Service Layer]
    E --> F[Repository Layer]
    F --> G[(PostgreSQL)]
    E --> H[(Redis Cache)]
    E --> I[Payment Gateway]
    E --> J[Email Service]
    E --> K[Background Workers]
```

### Architectural Layers

| Layer       | Responsibility                                                |
| ----------- | ------------------------------------------------------------- |
| Handler     | Handles HTTP requests and responses                           |
| Service     | Implements business logic                                     |
| Repository  | Manages database operations                                   |
| Model       | Defines database entities                                     |
| DTO         | Defines request and response structures                       |
| Middleware  | Handles authentication, authorization, and request processing |
| Integration | Connects external services                                    |
| Worker      | Processes asynchronous background tasks                       |

### Design Principles

- Separation of concerns.
- Dependency injection.
- Single Responsibility Principle.
- Interface-driven design where appropriate.
- Reusable business components.
- Centralized error handling.
- Context-aware database operations.
- Transaction-safe business operations.

---

## 📁 Project Structure

```text
commercecore/
│
├── cmd/
│   └── api/
│       └── main.go
│
├── internal/
│   ├── app/
│   │   └── app.go
│   │
│   ├── config/
│   │   └── config.go
│   │
│   ├── database/
│   │   ├── postgres.go
│   │   ├── redis.go
│   │   └── transaction.go
│   │
│   ├── middleware/
│   │   ├── authentication.go
│   │   ├── authorization.go
│   │   ├── rate_limit.go
│   │   ├── logger.go
│   │   └── recovery.go
│   │
│   ├── common/
│   │   ├── response/
│   │   ├── errors/
│   │   ├── pagination/
│   │   ├── validator/
│   │   └── utils/
│   │
│   ├── modules/
│   │   ├── auth/
│   │   ├── users/
│   │   ├── categories/
│   │   ├── brands/
│   │   ├── products/
│   │   ├── product_variants/
│   │   ├── inventory/
│   │   ├── carts/
│   │   ├── wishlists/
│   │   ├── addresses/
│   │   ├── shipping/
│   │   ├── coupons/
│   │   ├── orders/
│   │   ├── payments/
│   │   ├── reviews/
│   │   ├── notifications/
│   │   ├── admin/
│   │   └── analytics/
│   │
│   ├── integrations/
│   │   ├── stripe/
│   │   ├── email/
│   │   └── storage/
│   │
│   └── workers/
│       ├── order_expiry.go
│       ├── email_worker.go
│       └── inventory_worker.go
│
├── migrations/
│   ├── 000001_create_users.up.sql
│   ├── 000001_create_users.down.sql
│   ├── 000002_create_categories.up.sql
│   ├── 000002_create_categories.down.sql
│   └── ...
│
├── docs/
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── tests/
│   ├── integration/
│   └── fixtures/
│
├── deployments/
│   └── docker/
│       └── Dockerfile
│
├── scripts/
│   ├── seed.go
│   └── generate_swagger.sh
│
├── .env.example
├── .gitignore
├── .dockerignore
├── docker-compose.yml
├── Makefile
├── go.mod
├── go.sum
└── README.md
```

---

## 🗄️ Database Design

PostgreSQL is used as the primary relational database.

The database schema is designed to maintain data integrity, support transactional operations, and provide efficient data retrieval.

### Core Database Tables

| Table                | Description                            |
| -------------------- | -------------------------------------- |
| users                | Customer and administrator information |
| roles                | User roles                             |
| permissions          | System permissions                     |
| user_roles           | User-role relationships                |
| role_permissions     | Role-permission relationships          |
| addresses            | Customer shipping addresses            |
| categories           | Product categories                     |
| brands               | Product brands                         |
| products             | Product information                    |
| product_variants     | Product configurations and SKUs        |
| product_images       | Product image references               |
| inventories          | Stock information                      |
| inventory_movements  | Inventory transaction history          |
| carts                | Customer shopping carts                |
| cart_items           | Shopping cart products                 |
| wishlists            | Customer wishlists                     |
| wishlist_items       | Wishlist products                      |
| coupons              | Discount codes                         |
| orders               | Customer orders                        |
| order_items          | Purchased product snapshots            |
| payments             | Payment transactions                   |
| shipments            | Shipment information                   |
| order_status_history | Order lifecycle history                |
| reviews              | Product reviews                        |
| notifications        | Customer notifications                 |

### Entity Relationship Diagram

```mermaid
erDiagram
    USERS ||--o{ ADDRESSES : has
    USERS ||--o{ CARTS : owns
    USERS ||--o{ ORDERS : places
    USERS ||--o{ REVIEWS : writes
    USERS ||--o{ WISHLISTS : owns

    CATEGORIES ||--o{ PRODUCTS : contains
    BRANDS ||--o{ PRODUCTS : identifies
    PRODUCTS ||--o{ PRODUCT_VARIANTS : has
    PRODUCTS ||--o{ PRODUCT_IMAGES : contains

    PRODUCT_VARIANTS ||--|| INVENTORIES : tracks
    PRODUCT_VARIANTS ||--o{ CART_ITEMS : added
    PRODUCT_VARIANTS ||--o{ ORDER_ITEMS : purchased

    CARTS ||--o{ CART_ITEMS : contains
    ORDERS ||--o{ ORDER_ITEMS : includes
    ORDERS ||--o{ PAYMENTS : receives
    ORDERS ||--o{ SHIPMENTS : ships
    ORDERS ||--o{ ORDER_STATUS_HISTORY : tracks

    COUPONS ||--o{ ORDERS : applies
    PRODUCTS ||--o{ REVIEWS : receives
```

### Database Engineering Practices

- UUID-based primary keys.
- Foreign key constraints.
- Unique constraints.
- Database indexing.
- PostgreSQL transactions.
- JSONB for flexible variant attributes.
- Decimal precision for monetary values.
- Soft deletion where appropriate.
- Historical order snapshots.
- Inventory movement tracking.

---

## 🔌 API Documentation

Base URL:

```text
http://localhost:8080/api/v1
```

### Authentication

| Method | Endpoint                | Description            |
| ------ | ----------------------- | ---------------------- |
| POST   | `/auth/register`        | Register a new user    |
| POST   | `/auth/login`           | Authenticate user      |
| POST   | `/auth/refresh`         | Refresh access token   |
| POST   | `/auth/logout`          | Logout user            |
| POST   | `/auth/forgot-password` | Request password reset |
| POST   | `/auth/reset-password`  | Reset password         |
| POST   | `/auth/verify-email`    | Verify email           |
| GET    | `/auth/me`              | Get authenticated user |
| POST   | `/auth/change-password` | Change password        |

### Products

| Method | Endpoint                 | Description           |
| ------ | ------------------------ | --------------------- |
| GET    | `/products`              | Get all products      |
| GET    | `/products/:id`          | Get product details   |
| GET    | `/products/slug/:slug`   | Get product by slug   |
| GET    | `/products/featured`     | Get featured products |
| GET    | `/products/new-arrivals` | Get new arrivals      |
| GET    | `/products/:id/related`  | Get related products  |
| POST   | `/admin/products`        | Create product        |
| PATCH  | `/admin/products/:id`    | Update product        |
| DELETE | `/admin/products/:id`    | Delete product        |

### Categories & Brands

| Method | Endpoint                | Description     |
| ------ | ----------------------- | --------------- |
| GET    | `/categories`           | Get categories  |
| GET    | `/categories/:id`       | Get category    |
| POST   | `/admin/categories`     | Create category |
| PATCH  | `/admin/categories/:id` | Update category |
| DELETE | `/admin/categories/:id` | Delete category |
| GET    | `/brands`               | Get brands      |
| POST   | `/admin/brands`         | Create brand    |

### Shopping Cart

| Method | Endpoint          | Description       |
| ------ | ----------------- | ----------------- |
| GET    | `/cart`           | Get customer cart |
| POST   | `/cart/items`     | Add cart item     |
| PATCH  | `/cart/items/:id` | Update cart item  |
| DELETE | `/cart/items/:id` | Remove cart item  |
| DELETE | `/cart`           | Clear cart        |

### Wishlist

| Method | Endpoint                      | Description          |
| ------ | ----------------------------- | -------------------- |
| GET    | `/wishlist`                   | Get wishlist         |
| POST   | `/wishlist/items`             | Add wishlist item    |
| DELETE | `/wishlist/items/:product_id` | Remove wishlist item |

### Inventory

| Method | Endpoint                       | Description           |
| ------ | ------------------------------ | --------------------- |
| GET    | `/admin/inventory`             | Get inventory         |
| GET    | `/admin/inventory/:variant_id` | Get variant inventory |
| POST   | `/admin/inventory/adjustments` | Adjust stock          |
| GET    | `/admin/inventory/movements`   | Get stock history     |

### Orders

| Method | Endpoint                   | Description         |
| ------ | -------------------------- | ------------------- |
| POST   | `/checkout`                | Place an order      |
| GET    | `/orders`                  | Get customer orders |
| GET    | `/orders/:id`              | Get order details   |
| POST   | `/orders/:id/cancel`       | Cancel an order     |
| GET    | `/orders/:id/tracking`     | Track an order      |
| GET    | `/admin/orders`            | Get all orders      |
| PATCH  | `/admin/orders/:id/status` | Update order status |

### Payments

| Method | Endpoint                     | Description            |
| ------ | ---------------------------- | ---------------------- |
| POST   | `/payments/create-intent`    | Create payment intent  |
| POST   | `/payments/confirm`          | Confirm payment flow   |
| GET    | `/payments/:id`              | Get payment details    |
| POST   | `/payments/webhooks/stripe`  | Process Stripe webhook |
| POST   | `/admin/payments/:id/refund` | Refund payment         |

### Shipping

| Method | Endpoint               | Description            |
| ------ | ---------------------- | ---------------------- |
| GET    | `/shipping/methods`    | Get shipping methods   |
| POST   | `/shipping/estimate`   | Estimate shipping cost |
| GET    | `/admin/shipments`     | Get shipments          |
| POST   | `/admin/shipments`     | Create shipment        |
| PATCH  | `/admin/shipments/:id` | Update shipment        |

### Reviews

| Method | Endpoint                | Description           |
| ------ | ----------------------- | --------------------- |
| GET    | `/products/:id/reviews` | Get product reviews   |
| POST   | `/products/:id/reviews` | Create product review |
| PATCH  | `/reviews/:id`          | Update review         |
| DELETE | `/reviews/:id`          | Delete review         |

### Administration & Analytics

| Method | Endpoint                         | Description          |
| ------ | -------------------------------- | -------------------- |
| GET    | `/admin/dashboard/overview`      | Dashboard overview   |
| GET    | `/admin/dashboard/sales`         | Sales statistics     |
| GET    | `/admin/dashboard/revenue`       | Revenue statistics   |
| GET    | `/admin/dashboard/top-products`  | Top-selling products |
| GET    | `/admin/dashboard/recent-orders` | Recent orders        |
| GET    | `/admin/users`                   | Manage users         |

> **Note:** This is the planned API surface. Individual endpoints should be marked complete only after implementation and testing.

---

## 📡 API Response Format

### Success Response

```json
{
  "success": true,
  "message": "Products retrieved successfully",
  "data": [
    {
      "id": "8c9b8e12-8d3e-4f9a-9d4b-123456789abc",
      "name": "Wireless Headphones",
      "price": "89.99",
      "sku": "WH-001"
    }
  ],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100,
    "total_pages": 5
  }
}
```

### Error Response

```json
{
  "success": false,
  "message": "Validation failed",
  "errors": [
    {
      "field": "email",
      "message": "A valid email address is required"
    }
  ]
}
```

### HTTP Status Codes

| Status | Description           |
| ------ | --------------------- |
| 200    | OK                    |
| 201    | Created               |
| 204    | No Content            |
| 400    | Bad Request           |
| 401    | Unauthorized          |
| 403    | Forbidden             |
| 404    | Not Found             |
| 409    | Conflict              |
| 422    | Unprocessable Entity  |
| 429    | Too Many Requests     |
| 500    | Internal Server Error |
| 503    | Service Unavailable   |

---

## 🔑 Authentication Flow

CommerceCore uses JWT-based authentication.

```mermaid
sequenceDiagram
    participant Client
    participant API
    participant Database

    Client->>API: POST /auth/login
    API->>Database: Verify user credentials
    Database-->>API: User information
    API->>API: Generate access and refresh tokens
    API-->>Client: Return tokens
    Client->>API: Request with access token
    API->>API: Validate JWT and permissions
    API->>Database: Retrieve requested resource
    Database-->>API: Resource data
    API-->>Client: Return API response
```

### Token Strategy

| Token         | Purpose                   |
| ------------- | ------------------------- |
| Access Token  | Authenticate API requests |
| Refresh Token | Obtain a new access token |

Recommended initial configuration:

- Access token lifetime: 15 minutes.
- Refresh token lifetime: 7 days.
- Refresh token rotation: Enabled.
- Refresh token revocation: Supported.

Store tokens securely and avoid exposing sensitive credentials.

---

## 🛒 Checkout & Order Processing

Checkout is implemented using PostgreSQL transactions to maintain data consistency.

### Order Processing Workflow

```mermaid
flowchart TD
    A[Customer Checkout] --> B[Validate Cart]
    B --> C[Validate Address]
    C --> D[Validate Coupon]
    D --> E[Begin Database Transaction]
    E --> F[Lock Inventory Rows]
    F --> G{Stock Available?}
    G -->|No| H[Rollback Transaction]
    G -->|Yes| I[Reserve Inventory]
    I --> J[Calculate Order Total]
    J --> K[Create Order]
    K --> L[Create Order Items]
    L --> M[Create Pending Payment]
    M --> N[Commit Transaction]
    N --> O[Process Payment]
    O --> P[Verify Payment Webhook]
    P --> Q[Update Order Status]
```

### Important Business Rules

- Product prices are calculated on the backend.
- Inventory is checked during checkout.
- Inventory reservations use database concurrency controls.
- Order creation is transactional.
- Order items preserve historical purchase details.
- Payment confirmation requires verified provider events.
- Duplicate webhook events are handled idempotently.
- Failed or expired orders release reserved inventory.

---

## ⚡ Redis Caching

Redis is used to reduce unnecessary database queries and improve response times.

### Cache Strategy

| Resource          | Strategy              |
| ----------------- | --------------------- |
| Product details   | Cache-aside           |
| Categories        | Cache-aside           |
| Featured products | Cache-aside           |
| Search results    | Short-lived cache     |
| Rate limiting     | Redis counters        |
| Sessions          | Controlled expiration |

### Example Cache Keys

```text
product:{product_id}
product:slug:{slug}
products:category:{category_id}
products:featured
categories:all
user:session:{user_id}
```

Suggested initial cache expiration:

- Product details: 5 minutes.
- Categories: 30 minutes.
- Featured products: 5 minutes.
- Search results: 1 minute.

PostgreSQL remains the source of truth for inventory, orders, and payments.

---

## 🔒 Security Practices

Security is an important part of the system architecture.

- Password hashing using bcrypt or Argon2id.
- JWT-based authentication.
- Role-based access control.
- Permission-based authorization.
- Request validation.
- SQL injection prevention through parameterized queries.
- Rate limiting.
- CORS configuration.
- Secure payment webhook verification.
- Refresh token rotation.
- Secure environment variable management.
- Sensitive data protection.
- Context-aware request processing.
- HTTPS for production deployments.

---

## 🚀 Installation

### Prerequisites

Make sure you have installed:

- [Go](https://go.dev/dl/)
- [PostgreSQL](https://www.postgresql.org/download/)
- [Redis](https://redis.io/download/)
- [Docker](https://www.docker.com/)
- [Git](https://git-scm.com/)

### 1. Clone the repository

```bash
git clone https://github.com/alive1258/commercecore.git

cd commercecore
```

### 2. Install dependencies

```bash
go mod download
```

### 3. Configure environment variables

Create your `.env` file:

```bash
cp .env.example .env
```

Configure your database, Redis, JWT, payment, email, and storage credentials.

Example:

```env
APP_NAME=CommerceCore
APP_ENV=development
APP_PORT=8080

DB_HOST=localhost
DB_PORT=5432
DB_USER=commerce
DB_PASSWORD=your_password
DB_NAME=commercecore
DB_SSLMODE=disable

REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

JWT_ACCESS_SECRET=your_secure_access_secret
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=168h

STRIPE_SECRET_KEY=
STRIPE_WEBHOOK_SECRET=
```

Never commit real credentials.

### 4. Create PostgreSQL database

```sql
CREATE DATABASE commercecore;
```

### 5. Run database migrations

Install the migration CLI if necessary.

```bash
migrate -path migrations \
  -database "postgres://commerce:your_password@localhost:5432/commercecore?sslmode=disable" \
  up
```

### 6. Start the application

```bash
go run ./cmd/api
```

The API should now be available at:

```text
http://localhost:8080
```

---

## 🐳 Docker Setup

You can run the development infrastructure using Docker Compose.

### Start services

```bash
docker compose up -d --build
```

### Check running containers

```bash
docker compose ps
```

### View logs

```bash
docker compose logs -f api
```

### Stop services

```bash
docker compose down
```

### Stop services and remove volumes

```bash
docker compose down -v
```

**Warning:** Removing volumes deletes the persisted local database and Redis data.

---

## 📚 Swagger API Documentation

CommerceCore uses Swagger for interactive API documentation.

Generate documentation:

```bash
swag init -g cmd/api/main.go -o docs
```

Once the application is running, access:

```text
http://localhost:8080/swagger/index.html
```

Swagger provides:

- Endpoint descriptions.
- Request and response schemas.
- Authentication requirements.
- Request parameters.
- Interactive API testing.

---

## 🧪 Testing

Run all tests:

```bash
go test ./...
```

Run tests with detailed output:

```bash
go test -v ./...
```

Run tests with race detection:

```bash
go test -race ./...
```

Run tests with coverage:

```bash
go test -cover ./...
```

Generate a coverage report:

```bash
go test -coverprofile=coverage.out ./...

go tool cover -html=coverage.out
```

### Testing Areas

| Area           | Coverage                              |
| -------------- | ------------------------------------- |
| Authentication | Registration, login, token validation |
| Products       | CRUD, filtering, pagination           |
| Inventory      | Stock adjustments, reservations       |
| Cart           | Cart operations and validation        |
| Orders         | Checkout and transaction handling     |
| Payments       | Webhook verification and idempotency  |
| Authorization  | Roles, permissions, ownership         |
| Database       | Repository and transaction testing    |

---

## 🧰 Development Commands

| Command                | Description           |
| ---------------------- | --------------------- |
| `go mod tidy`          | Clean dependencies    |
| `go mod download`      | Download dependencies |
| `go run ./cmd/api`     | Start application     |
| `go build ./...`       | Build packages        |
| `go test ./...`        | Run tests             |
| `go test -race ./...`  | Run race detection    |
| `go vet ./...`         | Analyze Go code       |
| `gofmt -w .`           | Format Go code        |
| `docker compose up -d` | Start containers      |
| `docker compose down`  | Stop containers       |

---

## 📈 Performance & Scalability

The application is designed with scalability and maintainability in mind.

### Database Optimization

- Strategic database indexing.
- Connection pooling.
- Efficient query design.
- Transaction management.
- Pagination.
- Avoidance of N+1 queries.
- Query plan analysis.

### Backend Optimization

- Redis caching.
- Context-aware operations.
- Goroutines for suitable concurrent tasks.
- Background workers.
- Graceful shutdown.
- Structured logging.
- Efficient resource management.

### Observability

- Request ID tracking.
- Application health checks.
- Readiness checks.
- Structured application logs.
- HTTP latency monitoring.
- Database connection monitoring.
- Error tracking.

---

## 🔄 CI/CD

GitHub Actions can automate the development workflow.

Recommended pipeline:

```mermaid
flowchart TD
    A[Push Code] --> B[GitHub Actions]
    B --> C[Install Go Dependencies]
    C --> D[Run gofmt and go vet]
    D --> E[Run Unit Tests]
    E --> F[Run Integration Tests]
    F --> G[Build Application]
    G --> H[Build Docker Image]
    H --> I[Deployment]
```

Recommended checks:

- Go formatting.
- Static analysis.
- Unit tests.
- Integration tests.
- Race detection.
- Application build.
- Docker image build.

---

## 🗺️ Development Roadmap

The following roadmap represents the intended project scope. Features should be marked complete as they are implemented and tested.

### Phase 1 — Foundation

- [ ] Project initialization.
- [ ] Echo server configuration.
- [ ] PostgreSQL integration.
- [ ] Redis integration.
- [ ] Centralized response handling.
- [ ] Middleware configuration.

### Phase 2 — Authentication & Users

- [ ] User registration and login.
- [ ] JWT authentication.
- [ ] Refresh token rotation.
- [ ] RBAC and permissions.
- [ ] Email verification.
- [ ] Password reset.
- [ ] User management.

### Phase 3 — Catalog Management

- [ ] Category management.
- [ ] Brand management.
- [ ] Product management.
- [ ] Product variants.
- [ ] SKU management.
- [ ] Product images.
- [ ] Search and filtering.
- [ ] Pagination and sorting.

### Phase 4 — Inventory

- [ ] Inventory tracking.
- [ ] Stock adjustments.
- [ ] Inventory movement history.
- [ ] Stock reservations.
- [ ] Concurrency-safe stock management.

### Phase 5 — Shopping Experience

- [ ] Shopping cart.
- [ ] Wishlist.
- [ ] Customer addresses.
- [ ] Coupon management.
- [ ] Shipping estimates.

### Phase 6 — Orders & Payments

- [ ] Checkout workflow.
- [ ] Transactional order creation.
- [ ] Order history.
- [ ] Order status management.
- [ ] Stripe integration.
- [ ] Payment webhook verification.
- [ ] Refund processing.
- [ ] Shipment tracking.

### Phase 7 — Administration

- [ ] Admin dashboard.
- [ ] User administration.
- [ ] Order administration.
- [ ] Sales analytics.
- [ ] Revenue reporting.
- [ ] Product reviews.

### Phase 8 — Production Readiness

- [ ] Unit tests.
- [ ] Integration tests.
- [ ] Swagger documentation.
- [ ] Docker configuration.
- [ ] GitHub Actions CI/CD.
- [ ] Structured logging.
- [ ] Monitoring.
- [ ] Security review.
- [ ] Deployment documentation.

---

## 🔮 Future Improvements

Potential future enhancements include:

- Multi-vendor marketplace.
- Multiple warehouse management.
- Elasticsearch / OpenSearch integration.
- Advanced product recommendation engine.
- Event-driven architecture.
- Transactional outbox pattern.
- Background job processing.
- Multi-currency support.
- Multi-tenancy.
- Loyalty and rewards system.
- Subscription-based products.
- Advanced sales analytics.

---

## 🤝 Contributing

Contributions, suggestions, and improvements are welcome.

1. Fork the repository.
2. Create a feature branch.
3. Implement your changes.
4. Write or update tests.
5. Commit your changes using Conventional Commits.
6. Push your branch.
7. Open a Pull Request.

Example:

```bash
git checkout -b feature/product-management

git add .

git commit -m "feat(products): implement product management"

git push origin feature/product-management
```

---

## 📌 Engineering Principles

This project emphasizes practical backend engineering principles:

- Clean and modular architecture.
- Maintainable Go code.
- Secure authentication and authorization.
- Database consistency and integrity.
- Transaction-safe order processing.
- Concurrency-safe inventory management.
- Reliable payment processing.
- Performance-conscious database design.
- Automated testing.
- Production-oriented deployment practices.

---

## 👨‍💻 Author

**Md. Zamirul Kabir Sajib**

Backend Engineer | Full-Stack Developer

- GitHub: [@alive1258](https://github.com/alive1258)
- LinkedIn: [Zamirul Kabir](https://linkedin.com/in/zamirul-kabir-575a41279/)
- Portfolio: [zamirul-kabir](https://alive1258.github.io/portfolio-zamirul-kabir)

Interested in backend engineering, scalable systems, database architecture, API development, and building practical software solutions.

---

## 📄 License

This project is licensed under the MIT License.

See the [LICENSE](LICENSE) file for details.

---

<p align="center">
  <strong>CommerceCore</strong>
  <br/>
  Building reliable foundations for modern commerce.
</p>
