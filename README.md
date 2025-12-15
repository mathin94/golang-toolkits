# golang-toolkits

A production-ready, reusable Go utility library designed for internal/shared use. Built with clean architecture, idiomatic Go patterns, and minimal external dependencies.

## Features

- **Structured Logging** - Context-aware logging with Zap
- **Database Utilities** - Connection pool wrappers for MySQL & PostgreSQL
- **Helpers** - String, number, currency, date, random, and URL utilities
- **HTTP Client** - REST client with convenient methods
- **HTTP Response** - Standardized API response utilities
- **Security** - JWT auth, password hashing (bcrypt/argon2), AES encryption
- **Middleware** - IP whitelist, rate limiting, traffic logging
- **Validation** - Struct validation with tags
- **Error Handling** - Centralized error management with wrapping
- **Configuration** - Environment-based config management
- **Constants** - Common constants and error codes

## Installation

```bash
go get github.com/mathin94/golang-toolkits
```

## Quick Start

### Logger

```go
import "github.com/mathin94/golang-toolkits/logger"

// Initialize logger
logger.Init(logger.Config{
    Level: "info",
    Development: false,
})

// Use with context
ctx := context.Background()
logger.Info(ctx, "User logged in", zap.String("user_id", "123"))
```

### Database (MySQL)

```go
import "github.com/mathin94/golang-toolkits/database/mysql"

db, err := mysql.New(mysql.Config{
    Host:     "localhost",
    Port:     3306,
    User:     "root",
    Password: "password",
    Database: "mydb",
    MaxOpenConns: 25,
})
defer db.Close()

// Use context-aware queries
rows, err := db.QueryContext(ctx, "SELECT * FROM users WHERE id = ?", userID)
```

### Database (PostgreSQL)

```go
import "github.com/mathin94/golang-toolkits/database/postgres"

db, err := postgres.New(postgres.Config{
    Host:     "localhost",
    Port:     5432,
    User:     "postgres",
    Password: "password",
    Database: "mydb",
    SSLMode:  "disable",
})
```

### Database (Redis)

```go
import "github.com/mathin94/golang-toolkits/database/redis"

// Single instance
client, err := redis.New(redis.Config{
    Host:     "localhost",
    Port:     "6379",
    Password: "",
    DB:       0,
    PoolSize: 10,
})
defer client.Close()

// Basic operations
err = client.Set(ctx, "key", "value", 5*time.Minute)
val, err := client.Get(ctx, "key").Result()

// JSON storage
user := User{Name: "John", Age: 30}
err = client.SetJSON(ctx, "user:123", user, time.Hour)
err = client.GetJSON(ctx, "user:123", &user)

// List operations
err = client.RPush(ctx, "queue", "task1", "task2")
task, err := client.LPop(ctx, "queue")

// Hash operations
err = client.HSet(ctx, "user:123", "name", "John")
name, err := client.HGet(ctx, "user:123", "name")

// Set operations
err = client.SAdd(ctx, "tags", "go", "redis", "api")
members, err := client.SMembers(ctx, "tags")

// Sorted set (leaderboard)
err = client.ZAdd(ctx, "scores", redis.Z{Score: 100, Member: "player1"})
top, err := client.ZRangeWithScores(ctx, "scores", 0, 9)

// Distributed lock
locked, err := client.SetNX(ctx, "lock:resource", "owner", 10*time.Second)

// Pub/Sub
err = client.Publish(ctx, "notifications", "new message")
pubsub := client.Subscribe(ctx, "notifications")
```

### String Helpers

```go
import str "github.com/mathin94/golang-toolkits/helpers/string"

// Truncate with suffix
result := str.TruncateWithSuffix("Hello World", 8, "...") // "Hello..."

// Convert to snake_case
snake := str.ToSnakeCase("HelloWorld") // "hello_world"

// Email validation
valid := str.IsEmail("user@example.com") // true

// Create URL slug
slug := str.Slug("My Blog Post Title!") // "my-blog-post-title"
```

### Number Helpers

```go
import "github.com/mathin94/golang-toolkits/helpers/number"

// Round to decimal places
price := number.Round(3.14159, 2) // 3.14

// Format with commas
formatted := number.FormatWithCommas(1234567) // "1,234,567"

// Calculate percentage
pct := number.Percentage(25, 100) // 25.0
```

### Currency Helpers

```go
import "github.com/mathin94/golang-toolkits/helpers/currency"

// Format currency
price := currency.Format(1234.56, currency.USD) // "$1,234.56"

// Convert to cents
cents := currency.ToCents(12.34) // 1234

// Calculate tax
tax := currency.CalculateTax(100, 10) // 10.0 (10% tax)

// Split amount
parts := currency.SplitAmount(100, 3) // [33.33, 33.33, 33.34]
```

### Date Helpers

```go
import "github.com/mathin94/golang-toolkits/helpers/date"

// Get today at midnight
today := date.Today()

// Beginning/end of month
start := date.BeginningOfMonth(time.Now())
end := date.EndOfMonth(time.Now())

// Check if weekend
isWeekend := date.IsWeekend(time.Now())

// Calculate age
age := date.Age(birthdate) // years
```

### Random Utilities

```go
import "github.com/mathin94/golang-toolkits/helpers/random"

// Generate random string
token, err := random.AlphanumericString(32)

// Generate UUID
uuid, err := random.UUID()

// Generate secure password
pwd, err := random.Password(16, true, true, true)

// Generate OTP code
code, err := random.Code(6) // "123456"
```

### URL Helpers

```go
import "github.com/mathin94/golang-toolkits/helpers/url"

// Add query parameters
url, err := url.AddQueryParam("https://api.example.com", "page", "1")

// Parse URL components
domain, _ := url.GetDomain("https://api.example.com/users")

// Join URL paths
joined, _ := url.Join("https://api.example.com", "users", "123")
```

### HTTP Client

```go
import "github.com/mathin94/golang-toolkits/http/client"

// Create client
c := client.New(client.Config{
    BaseURL: "https://api.example.com",
    Timeout: 30 * time.Second,
})

// Set bearer token
c.SetBearerToken("your-token")

// Make requests
resp, err := c.Get(ctx, "/users/123", nil)
if resp.IsSuccess() {
    var user User
    resp.JSON(&user)
}
```

### HTTP Response

```go
import "github.com/mathin94/golang-toolkits/http/response"

func handler(w http.ResponseWriter, r *http.Request) {
    // Success response
    response.OK(w, user, "User fetched successfully")
    
    // Error response
    response.BadRequest(w, "Invalid input")
    
    // Paginated response
    response.Paginated(w, users, page, perPage, total)
}
```

### JWT Authentication

```go
import "github.com/mathin94/golang-toolkits/security/jwt"

jwtManager := jwt.New(jwt.Config{
    Secret:         "your-secret-key",
    Issuer:         "your-app",
    AccessDuration: 15 * time.Minute,
})

// Generate tokens
accessToken, refreshToken, err := jwtManager.GenerateTokenPair("user123", "user@example.com", "admin")

// Validate token
claims, err := jwtManager.ValidateToken(accessToken)
```

### Password Hashing

```go
import "github.com/mathin94/golang-toolkits/security/password"

// Hash with bcrypt
hash, err := password.HashBcrypt("mypassword")

// Verify
valid := password.VerifyBcrypt("mypassword", hash)

// Hash with Argon2
hash, err := password.HashArgon2("mypassword", password.DefaultArgon2Params())

// Verify Argon2
valid, err := password.VerifyArgon2("mypassword", hash)

// Validate password strength
err := password.ValidatePasswordStrength("MyP@ssw0rd", 8)
```

### Encryption (AES)

```go
import "github.com/mathin94/golang-toolkits/security/encryption"

// Generate key
key, err := encryption.GenerateKey(32) // AES-256

// Encrypt string
encrypted, err := encryption.EncryptString("secret data", key)

// Decrypt string
decrypted, err := encryption.DecryptString(encrypted, key)

// Quick encrypt with passphrase
encrypted, err := encryption.EncryptWithPassphrase("data", "my-passphrase")
```

### Middleware

The middleware package is organized by framework for cleaner imports. Each framework uses **consistent function names** (NewIPWhitelist, NewRateLimiter, NewTrafficLogger).

#### Standard net/http

```go
import "github.com/mathin94/golang-toolkits/middleware/http"

// IP Whitelist
whitelist := http.NewIPWhitelist([]string{
    "127.0.0.1",
    "192.168.1.0/24",
})
http.Handle("/admin", whitelist.Handler(adminHandler))

// Rate Limiter (10 req/sec, burst 20)
limiter := http.NewRateLimiter(10, 20)
http.Handle("/api", limiter.Handler(apiHandler))

// Traffic Logger
logger := http.NewTrafficLogger(yourLogger)
http.Handle("/", logger.Handler(mainHandler))
```

#### Gin Framework

```go
import "github.com/mathin94/golang-toolkits/middleware/gin"

// IP Whitelist
whitelist := gin.NewIPWhitelist([]string{"127.0.0.1"})
router.Use(whitelist.Handler())

// Rate Limiter
limiter := gin.NewRateLimiter(10, 20)
router.Use(limiter.Handler())

// Traffic Logger
logger := gin.NewTrafficLogger(yourLogger)
router.Use(logger.Handler())
```

#### Echo Framework

```go
import "github.com/mathin94/golang-toolkits/middleware/echo"

// IP Whitelist
whitelist := echo.NewIPWhitelist([]string{"127.0.0.1"})
e.Use(whitelist.Handler())

// Rate Limiter
limiter := echo.NewRateLimiter(10, 20)
e.Use(limiter.Handler())

// Traffic Logger
logger := echo.NewTrafficLogger(yourLogger)
e.Use(logger.Handler())
```

#### Fiber Framework

```go
import "github.com/mathin94/golang-toolkits/middleware/fiber"

// IP Whitelist
whitelist := fiber.NewIPWhitelist([]string{"127.0.0.1"})
app.Use(whitelist.Handler())

// Rate Limiter
limiter := fiber.NewRateLimiter(10, 20)
app.Use(limiter.Handler())

// Traffic Logger
logger := fiber.NewTrafficLogger(yourLogger)
app.Use(logger.Handler())
```

### Validation

```go
import "github.com/mathin94/golang-toolkits/validator"

type User struct {
    Email string `validate:"required,email"`
    Age   int    `validate:"required,min=18,max=100"`
    Name  string `validate:"required,min=2,max=50"`
}

v := validator.New()
if err := v.Validate(user); err != nil {
    // Handle validation errors
}

// Quick validators
err := validator.Email("user@example.com")
err := validator.MinLength("password", 8)
```

### Error Handling

```go
import "github.com/mathin94/golang-toolkits/errors"

// Create app error
err := errors.NotFound("User not found")

// Wrap existing error
err := errors.Wrap(dbErr, "DB_ERROR", "Failed to query user", http.StatusInternalServerError)

// Add details
err := errors.BadRequest("Invalid input").WithDetails(map[string]interface{}{
    "field": "email",
    "reason": "invalid format",
})

// Check error type
if errors.Is(err, "NOT_FOUND") {
    // Handle not found
}

// Get status code
statusCode := errors.GetStatusCode(err)
```

### Configuration

```go
import "github.com/mathin94/golang-toolkits/config"

// Load from environment
cfg := config.New()
cfg.LoadFromEnv()

// Get values with defaults
port := cfg.GetInt("PORT", 8080)
debug := cfg.GetBool("DEBUG", false)
timeout := cfg.GetDuration("TIMEOUT", 30*time.Second)

// Quick env access
dbHost := config.GetEnv("DB_HOST", "localhost")
isProduction := config.IsProduction()
```

## Package Structure

```
golang-toolkits/
├── logger/              # Structured logging with Zap
├── database/
│   ├── mysql/          # MySQL connection pool
│   └── postgres/       # PostgreSQL connection pool
├── helpers/
│   ├── string/         # String manipulation
│   ├── number/         # Number formatting and operations
│   ├── currency/       # Currency operations
│   ├── date/           # Date/time utilities
│   ├── random/         # Random generation
│   └── url/            # URL manipulation
├── http/
│   ├── client/         # HTTP client wrapper
│   └── response/       # Standardized API responses
├── security/
│   ├── jwt/            # JWT token management
│   ├── password/       # Password hashing
│   └── encryption/     # AES encryption
├── middleware/
│   ├── whitelist_ip.go    # IP whitelisting
│   ├── rate_limiter.go    # Rate limiting
│   └── traffic_log.go     # Request logging
├── validator/          # Struct validation
├── errors/             # Error handling
├── constants/          # Common constants
└── config/             # Configuration management
```

## Best Practices

### Context Awareness

All database operations and HTTP requests support `context.Context`:

```go
ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

result, err := db.QueryContext(ctx, query, args...)
```

### Thread Safety

- Database connection pools are thread-safe
- Rate limiters use mutex protection
- Logger instances are safe for concurrent use

### Error Handling

Always wrap errors with context:

```go
if err != nil {
    return errors.Wrap(err, "DB_ERROR", "Failed to fetch user", http.StatusInternalServerError)
}
```

### Configuration

Use environment variables for configuration:

```bash
export LOG_LEVEL=info
export DB_HOST=localhost
export DB_PORT=3306
export JWT_SECRET=your-secret-key
```

## Dependencies

- `go.uber.org/zap` - Structured logging
- `github.com/go-sql-driver/mysql` - MySQL driver
- `github.com/lib/pq` - PostgreSQL driver
- `github.com/golang-jwt/jwt/v5` - JWT tokens
- `golang.org/x/crypto` - Password hashing & encryption
- `golang.org/x/time` - Rate limiting

## Testing

```bash
go test ./...
```

## License

MIT License - See LICENSE file for details

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## Support

For issues or questions, please open an issue on GitHub.

---

**Note**: This is an internal/shared library. Ensure you have proper access credentials before installation.
