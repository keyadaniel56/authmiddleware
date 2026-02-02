# Auth Middleware

A lightweight JWT authentication middleware for Go applications using the Gin web framework.

## Features

- JWT token validation
- Bearer token support
- User context extraction (user_id, email)
- Environment-based configuration
- Easy integration with Gin applications

## Installation

```bash
go get github.com/gin-gonic/gin
go get github.com/golang-jwt/jwt/v5
go get github.com/joho/godotenv
```

## Configuration

Create a `.env` file in your project root:

```env
PORT=8080
JWT_SECRET=your-secret-key-here
```

## Usage

```go
package main

import (
    "authmiddleware/config"
    "authmiddleware/middlewares"
    "github.com/gin-gonic/gin"
)

func main() {
    config.LoadEnv()
    
    r := gin.Default()
    
    // Apply auth middleware to protected routes
    protected := r.Group("/api")
    protected.Use(middlewares.AuthMiddleware())
    {
        protected.GET("/profile", getProfile)
        protected.POST("/data", postData)
    }
    
    r.Run(":" + config.AppConfig.Port)
}

func getProfile(c *gin.Context) {
    userID := c.GetString("user_id")
    email := c.GetString("email")
    
    c.JSON(200, gin.H{
        "user_id": userID,
        "email":   email,
    })
}
```

## API

### AuthMiddleware()

Returns a Gin middleware function that validates JWT tokens from the Authorization header.

**Headers:**
- `Authorization: Bearer <token>` or `Authorization: <token>`

**Context Values:**
- `user_id`: Extracted from JWT claims
- `email`: Extracted from JWT claims

**Responses:**
- `401`: Missing token
- `400`: Invalid token

## Project Structure

```
authmiddleware/
├── config/
│   └── config.go          # Configuration management
├── middlewares/
│   └── authmiddleware.go  # JWT middleware implementation
├── tests/                 # Test files
├── go.mod                 # Go module file
├── go.sum                 # Go dependencies
└── README.md             # This file
```

## Testing

Run tests with:

```bash
go test ./...
```

## License

MIT License