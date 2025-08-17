# User Management API

A RESTful API built with Go (Golang) for user management with JWT authentication, following industry best practices and clean architecture.

## Features

- User registration and authentication
- JWT-based authorization
- Password hashing with bcrypt
- MySQL database integration
- Clean architecture (Repository, Service, Controller pattern)
- Input validation
- Error handling
- CORS support
- Environment-based configuration

## Project Structure

```
basicapp/
├── config/
│   └── database.go          # Database configuration and connection
├── controllers/
│   └── user_controller.go   # HTTP handlers for user operations
├── middleware/
│   └── auth.go             # JWT authentication middleware
├── models/
│   └── user.go             # User data models and structs
├── repositories/
│   └── user_repository.go  # Database operations layer
├── routes/
│   └── user_routes.go      # API route definitions
├── services/
│   └── user_service.go     # Business logic layer
├── utils/
│   └── jwt.go              # JWT utility functions
├── .env                    # Environment variables
├── go.mod                  # Go module dependencies
├── main.go                 # Application entry point
└── README.md               # Project documentation
```

## Prerequisites

- Go 1.21 or higher
- MySQL 5.7 or higher
- Git

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd basicapp
```

2. Install dependencies:
```bash
go mod tidy
```

3. Create MySQL database:
```sql
CREATE DATABASE golangdb;
```

4. Configure environment variables in `.env`:
```env
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=golangdb
JWT_SECRET=your-secret-key-here
PORT=8080
```

5. Run the application:
```bash
go run main.go
```

The server will start on `http://localhost:8080`

## API Endpoints

### Public Endpoints

#### Register User
- **POST** `/api/auth/register`
- **Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123"
}
```
- **Response:**
```json
{
  "message": "User created successfully",
  "user": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

#### Login User
- **POST** `/api/auth/login`
- **Body:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```
- **Response:**
```json
{
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "created_at": "2024-01-01T10:00:00Z",
      "updated_at": "2024-01-01T10:00:00Z"
    }
  }
}
```

### Protected Endpoints (Require JWT Token)

All protected endpoints require the `Authorization` header:
```
Authorization: Bearer <your-jwt-token>
```

#### Get Current User Profile
- **GET** `/api/profile`
- **Response:**
```json
{
  "message": "Profile retrieved successfully",
  "user": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

#### Get All Users
- **GET** `/api/users`
- **Response:**
```json
{
  "message": "Users retrieved successfully",
  "users": [...],
  "count": 10
}
```

#### Get User by ID
- **GET** `/api/users/:id`
- **Response:**
```json
{
  "message": "User retrieved successfully",
  "user": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:00:00Z"
  }
}
```

#### Update User
- **PUT** `/api/users/:id`
- **Body:**
```json
{
  "name": "John Smith",
  "email": "johnsmith@example.com"
}
```
- **Response:**
```json
{
  "message": "User updated successfully",
  "user": {
    "id": 1,
    "name": "John Smith",
    "email": "johnsmith@example.com",
    "created_at": "2024-01-01T10:00:00Z",
    "updated_at": "2024-01-01T10:30:00Z"
  }
}
```

#### Delete User
- **DELETE** `/api/users/:id`
- **Response:**
```json
{
  "message": "User deleted successfully"
}
```

### Health Check
- **GET** `/health`
- **Response:**
```json
{
  "status": "OK",
  "message": "User Management API is running",
  "version": "1.0.0"
}
```

## Testing with cURL

### Register a new user:
```bash
curl -X POST http://localhost:8080/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Login:
```bash
curl -X POST http://localhost:8080/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Get profile (replace TOKEN with actual JWT token):
```bash
curl -X GET http://localhost:8080/api/profile \
  -H "Authorization: Bearer TOKEN"
```

## Architecture & Best Practices

### Clean Architecture
- **Controllers**: Handle HTTP requests and responses
- **Services**: Contain business logic
- **Repositories**: Handle database operations
- **Models**: Define data structures
- **Middleware**: Handle cross-cutting concerns (authentication, CORS)
- **Utils**: Utility functions (JWT operations)

### Security Features
- Password hashing using bcrypt
- JWT token-based authentication
- Input validation
- SQL injection prevention through prepared statements
- CORS configuration

### Error Handling
- Consistent error response format
- Proper HTTP status codes
- Detailed error messages for development

### Database Design
- Auto-incrementing primary keys
- Unique constraints on email
- Timestamps for audit trail
- Proper indexing for performance

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| DB_HOST | MySQL host | localhost |
| DB_PORT | MySQL port | 3306 |
| DB_USER | MySQL username | root |
| DB_PASSWORD | MySQL password | (empty) |
| DB_NAME | Database name | golangdb |
| JWT_SECRET | JWT signing secret | (required) |
| PORT | Server port | 8080 |

## Development

### Running in Development Mode
Change the Gin mode in `main.go`:
```go
gin.SetMode(gin.DebugMode) // Enable debug mode
```

### Adding New Features
1. Add models in `models/`
2. Create repository methods in `repositories/`
3. Implement business logic in `services/`
4. Add controllers in `controllers/`
5. Define routes in `routes/`

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

This project is licensed under the MIT License.
