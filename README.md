# RSS Aggregator Backend

A robust, production-ready RSS feed aggregator backend built with Go. This service automatically scrapes and aggregates RSS feeds, allowing users to follow multiple feeds and retrieve posts in a unified feed.

## 🎯 Overview

This backend service provides a RESTful API for managing RSS feeds and users. It continuously scrapes RSS feeds in the background using concurrent goroutines, stores posts in a PostgreSQL database, and allows users to follow feeds and retrieve aggregated posts.

## 🚀 Features

- **User Management**: Create users with auto-generated API keys
- **Feed Management**: Add RSS feeds to the system
- **Feed Following**: Users can follow/unfollow feeds
- **Background Scraping**: Concurrent RSS feed fetching using goroutines
- **Post Aggregation**: Automatically fetch and store posts from followed feeds
- **Authentication**: API key-based authentication middleware
- **CORS Support**: Cross-origin resource sharing enabled

## 🏗️ Architecture

### Tech Stack

- **Language**: Go 1.25.5
- **Web Framework**: Chi Router (lightweight, idiomatic HTTP router)
- **Database**: PostgreSQL
- **ORM/Query Builder**: SQLC (compile-time checked SQL queries)
- **Database Migrations**: Goose
- **Dependencies**:
  - `github.com/go-chi/chi` - HTTP router
  - `github.com/go-chi/cors` - CORS middleware
  - `github.com/lib/pq` - PostgreSQL driver
  - `github.com/google/uuid` - UUID generation
  - `github.com/joho/godotenv` - Environment variable management

### Project Structure

```
.
├── main.go                      # Application entry point & route definitions
├── handler_*.go                 # HTTP request handlers
├── middleware_auth.go           # Authentication middleware
├── models.go                    # Data models & conversions
├── json.go                      # JSON response helpers
├── rss.go                       # RSS feed parsing
├── scraper.go                   # Background scraping logic
├── internal/
│   ├── auth/                    # Authentication utilities
│   └── database/                # SQLC generated database code
└── sql/
    ├── schema/                  # Database migration files
    └── queries/                 # SQL query definitions
```

## 📊 Database Schema

### Users
- `id` (UUID, PK)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)
- `name` (TEXT)
- `api_key` (TEXT, UNIQUE) - Auto-generated on user creation

### Feeds
- `id` (UUID, PK)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)
- `name` (TEXT)
- `url` (TEXT, UNIQUE)
- `user_id` (UUID, FK → users.id)
- `last_fetched_at` (TIMESTAMP) - Tracks last scrape time

### Feed Follows
- `id` (UUID, PK)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)
- `user_id` (UUID, FK → users.id)
- `feed_id` (UUID, FK → feeds.id)
- UNIQUE constraint on (user_id, feed_id)

### Posts
- `id` (UUID, PK)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)
- `title` (TEXT)
- `description` (TEXT, nullable)
- `published_at` (TIMESTAMP)
- `url` (TEXT, UNIQUE)
- `feed_id` (UUID, FK → feeds.id)

## 🔌 API Endpoints

### Health Check
```
GET /v1/healthz
```
Returns server readiness status.

**Response**: `200 OK`
```json
{}
```

### Error Test
```
GET /v1/err
```
Test endpoint for error handling.

**Response**: `500 Internal Server Error`

### Users

#### Create User
```
POST /v1/users
```

**Request Body**:
```json
{
  "name": "John Doe"
}
```

**Response**: `201 Created`
```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "name": "John Doe",
  "api_key": "generated_api_key"
}
```

#### Get Current User
```
GET /v1/users
```
**Headers**: `Authorization: ApiKey {your_api_key}`

**Response**: `200 OK`
```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "name": "John Doe",
  "api_key": "your_api_key"
}
```

### Feeds

#### Create Feed
```
POST /v1/feeds
```
**Headers**: `Authorization: ApiKey {your_api_key}`

**Request Body**:
```json
{
  "name": "TechCrunch",
  "url": "https://techcrunch.com/feed/"
}
```

**Response**: `201 Created`
```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "name": "TechCrunch",
  "url": "https://techcrunch.com/feed/",
  "user_id": "uuid"
}
```

#### Get All Feeds
```
GET /v1/feeds
```

**Response**: `201 OK`
```json
[
  {
    "id": "uuid",
    "created_at": "timestamp",
    "updated_at": "timestamp",
    "name": "TechCrunch",
    "url": "https://techcrunch.com/feed/",
    "user_id": "uuid"
  }
]
```

### Feed Follows

#### Follow Feed
```
POST /v1/feed_follows
```
**Headers**: `Authorization: ApiKey {your_api_key}`

**Request Body**:
```json
{
  "feed_id": "uuid"
}
```

**Response**: `201 Created`
```json
{
  "id": "uuid",
  "created_at": "timestamp",
  "updated_at": "timestamp",
  "user_id": "uuid",
  "feed_id": "uuid"
}
```

#### Get User's Followed Feeds
```
GET /v1/feed_follows
```
**Headers**: `Authorization: ApiKey {your_api_key}`

**Response**: `201 OK`
```json
[
  {
    "id": "uuid",
    "created_at": "timestamp",
    "updated_at": "timestamp",
    "user_id": "uuid",
    "feed_id": "uuid"
  }
]
```

#### Unfollow Feed
```
DELETE /v1/feed_follows/{feedFollowID}
```
**Headers**: `Authorization: ApiKey {your_api_key}`

**Response**: `200 OK`
```json
{}
```

### Posts

#### Get Posts from Followed Feeds
```
GET /v1/posts
```
**Headers**: `Authorization: ApiKey {your_api_key}`

**Response**: `200 OK`
```json
[
  {
    "id": "uuid",
    "created_at": "timestamp",
    "updated_at": "timestamp",
    "title": "Post Title",
    "description": "Post description or null",
    "published_at": "timestamp",
    "url": "https://example.com/post",
    "feed_id": "uuid"
  }
]
```
Returns the 10 most recent posts from all feeds the user follows, ordered by `published_at` DESC.

## ⚙️ Background Scraper

The RSS scraper runs concurrently in the background, continuously fetching new posts from feeds.

### How It Works

1. **Concurrent Workers**: Launches 10 goroutines by default
2. **Scheduled Fetching**: Runs every 1 minute
3. **Smart Queue**: Fetches feeds that haven't been updated recently (NULLS FIRST)
4. **Duplicate Prevention**: Uses URL unique constraint to prevent duplicate posts
5. **Error Handling**: Gracefully handles feed fetch failures without crashing

### Scraper Logic Flow

```
Ticker (every 1 min)
    ↓
Fetch next 10 feeds (oldest last_fetched_at)
    ↓
Spawn 10 concurrent goroutines
    ↓
Each goroutine:
    1. Mark feed as fetched
    2. Parse RSS feed XML
    3. Extract posts
    4. Insert posts into database
    5. Skip duplicates
```

## 🔐 Authentication

The API uses API key-based authentication:

1. User creates an account via `POST /v1/users`
2. Server generates a unique API key using SHA256 hash
3. User includes API key in subsequent requests
4. Middleware validates API key and injects user context

**Header Format**:
```
Authorization: ApiKey {your_api_key_here}
```

## 🚦 Getting Started

### Prerequisites

- Go 1.25.5 or higher
- PostgreSQL database
- Goose (for migrations)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/RuneRogue/RSS-Aggregator.git
cd RSS-Aggregator
```

2. Install dependencies:
```bash
go mod download
go mod vendor
```

3. Set up environment variables (create `.env` file):
```env
PORT=8080
DB_URL=postgres://username:password@localhost:5432/rss_aggregator?sslmode=disable
```

4. Run database migrations:
```bash
goose -dir sql/schema postgres "${DB_URL}" up
```

5. Generate database code with SQLC:
```bash
sqlc generate
```

6. Run the server:
```bash
go run .
```

The server will start on the port specified in your `.env` file.

## 🧪 Testing the API

### Create a User
```bash
curl -X POST http://localhost:8080/v1/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe"}'
```

Save the returned `api_key` for subsequent requests.

### Add a Feed
```bash
curl -X POST http://localhost:8080/v1/feeds \
  -H "Content-Type: application/json" \
  -H "Authorization: ApiKey YOUR_API_KEY" \
  -d '{
    "name":"TechCrunch",
    "url":"https://techcrunch.com/feed/"
  }'
```

### Follow a Feed
```bash
curl -X POST http://localhost:8080/v1/feed_follows \
  -H "Content-Type: application/json" \
  -H "Authorization: ApiKey YOUR_API_KEY" \
  -d '{"feed_id":"FEED_UUID"}'
```

### Get Your Posts
```bash
curl http://localhost:8080/v1/posts \
  -H "Authorization: ApiKey YOUR_API_KEY"
```

## 📝 Development

### Adding New Database Queries

1. Write SQL queries in `sql/queries/*.sql`
2. Run `sqlc generate` to generate Go code
3. Use generated functions in handlers

### Adding New Migrations

1. Create new migration file: `sql/schema/00X_description.sql`
2. Include `-- +goose Up` and `-- +goose Down` sections
3. Run `goose -dir sql/schema postgres "${DB_URL}" up`

## 🔧 Configuration

The scraper can be configured in [main.go](main.go#L40):

```go
go startScraping(apiCfg.DB, 10, time.Minute)
```

- **First parameter**: Number of concurrent workers (default: 10)
- **Second parameter**: Time between scraping cycles (default: 1 minute)

## 🛡️ Error Handling

- **400 Bad Request**: Invalid input or parsing errors
- **403 Forbidden**: Authentication failure
- **500 Internal Server Error**: Server-side errors

All errors are returned in JSON format:
```json
{
  "error": "Error message description"
}
```

## 📦 Dependencies Management

This project uses Go modules with vendoring:

```bash
go mod download    # Download dependencies
go mod vendor      # Create vendor directory
go mod tidy        # Clean up dependencies
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Open a Pull Request

## 📄 License

This project is open-source and available under the MIT License.

## 👨‍💻 Author

**RuneRogue**

## 🙏 Acknowledgments

- Built following best practices from the Go community
- Uses SQLC for type-safe SQL queries
- Inspired by modern RSS aggregation services

---

**Note**: This is a backend-only service. You'll need to build a frontend or use API clients (like Postman/curl) to interact with it.
