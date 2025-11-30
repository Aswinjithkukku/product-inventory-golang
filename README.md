
## 🚦 Getting Started

### Prerequisites

- Go 1.21 or higher
- PostgreSQL 16
- Docker (optional, for running PostgreSQL)

### Installation

1. **Clone the repository**
git clone https://github.com/aswinjithkukku/product-inventory-api.git
cd product-inventory-api

2. **Install dependencies**
go mod download
go mod tidy

3. **Set up environment variables**
cp .env.example .env

4. **Start PostgreSQL** (using Docker)
docker run --name product-db
-e POSTGRES_USER=postgres
-e POSTGRES_PASSWORD=yourpassword
-e POSTGRES_DB=product_db
-p 5432:5432
-d postgres:16-alpine

Or use docker-compose:
docker-compose up -d

5. **Generate Ent code**
go generate ./ent

6. **Run the application**
go run cmd/api/main.go

The API will be available at `http://localhost:8080`

## 📚 API Endpoints

### Health Check
GET /health


### Products

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/products` | Create a new product |
| GET | `/api/v1/products` | List all products (paginated) |
| GET | `/api/v1/products/:id` | Get product by ID |
| PATCH | `/api/v1/products/:id` | Update product (partial) |
| PUT | `/api/v1/products/:id` | Update product (full) |
| DELETE | `/api/v1/products/:id` | Soft delete product |
| POST | `/api/v1/products/bulk` | Bulk create products |

### Orders

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/orders` | Create new order with items |
| GET | `/api/v1/orders` | List all orders (paginated) |
| GET | `/api/v1/orders/:id` | Get order with items |
| PATCH | `/api/v1/orders/:id/status` | Update order status |
| POST | `/api/v1/orders/:id/cancel` | Cancel order (restores stock) |
| POST | `/api/v1/orders/:id/process` | Process order asynchronously |

## 🧪 Example API Calls

### Create a Product
curl -X POST http://localhost:8080/api/v1/products
-H "Content-Type: application/json"
-d '{
"name": "Gaming Laptop",
"description": "High-performance gaming laptop",
"price": 1299.99,
"stock": 50,
"sku": "LAP-GAME-001"
}'