# Bitwise Permission & Feature Flag System

A production-ready Go backend implementing bitwise permissions and feature flags with JWT authentication.

## Features

- **Bitwise Permissions**: Efficient permission checking using bitwise operations
- **Feature Flags**: User-level feature toggles using bitwise masks
- **JWT Authentication**: Secure token-based authentication with embedded permissions
- **Clean Architecture**: Separation of concerns with handlers, services, and repositories
- **SQLC Integration**: Type-safe SQL queries
- **PostgreSQL**: Robust database with proper schema design

## Quick Start

1. **Run everything with Docker**:
   ```bash
   make run
   ```

2. **Or run database only**:
   ```bash
   make docker-up
   make run-local
   ```

## API Endpoints

### Authentication
- `POST /auth/register` - Register new user
- `POST /auth/login` - Login user

### Roles
- `POST /roles` - Create role (requires MANAGE_ROLES)
- `GET /roles` - List all roles
- `PUT /roles/{id}/permissions` - Update role permissions (requires MANAGE_ROLES)

### Users
- `GET /users/{id}` - Get user details
- `PUT /users/{id}/role` - Update user role (requires EDIT_USER)
- `PUT /users/{id}/features` - Update user features (requires EDIT_USER)

### Protected Resources
- `GET /reports` - View reports (requires VIEW_REPORTS)
- `DELETE /users/{id}` - Delete user (requires DELETE_USER)

### Feature-Gated Endpoints
- `GET /beta/dashboard` - Beta dashboard (requires FEATURE_BETA_DASHBOARD)
- `GET /content` - Ad-free content (requires FEATURE_ADS_FREE)

## Permission Constants

```go
PERM_CREATE_USER  = 1   // 0000001
PERM_EDIT_USER    = 2   // 0000010
PERM_DELETE_USER  = 4   // 0000100
PERM_VIEW_REPORTS = 8   // 0001000
PERM_EXPORT_DATA  = 16  // 0010000
PERM_MANAGE_ROLES = 32  // 0100000
PERM_SUPER_ADMIN  = 64  // 1000000
```

## Feature Flags

```go
FEATURE_DARK_MODE      = 1  // 0001
FEATURE_BETA_DASHBOARD = 2  // 0010
FEATURE_NEW_SEARCH     = 4  // 0100
FEATURE_ADS_FREE       = 8  // 1000
```

## How Bitwise Operations Work

### Permissions
Permissions use bitwise OR to combine multiple permissions:
```go
// Admin role: all permissions
permission_mask = 127  // 1111111 in binary

// Editor role: CREATE + EDIT + DELETE + VIEW
permission_mask = 1 + 2 + 4 + 8 = 15  // 0001111 in binary

// Check if user has VIEW_REPORTS permission (8)
hasPermission = permission_mask & 8 != 0
// 15 & 8 = 8 (true), 7 & 8 = 0 (false)
```

### Feature Flags
Feature flags work the same way:
```go
// Enable DARK_MODE + BETA_DASHBOARD
feature_mask = 1 + 2 = 3  // 0011 in binary

// Check if user has BETA_DASHBOARD feature (2)
hasFeature = feature_mask & 2 != 0
// 3 & 2 = 2 (true), 1 & 2 = 0 (false)
```

## Sample API Requests

### Register User
```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "password123", "role_id": 1}'
```

### Login
```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "password123"}'
```

### Enable Features
```bash
curl -X PUT http://localhost:8080/users/1/features \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN" \
  -d '{"feature_mask": 3}'  # Enables DARK_MODE + BETA_DASHBOARD
```

### Access Feature-Gated Content
```bash
# Login again to get updated JWT with new feature_mask
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "admin@example.com", "password": "password123"}'

# Access beta dashboard (requires FEATURE_BETA_DASHBOARD)
curl -X GET http://localhost:8080/beta/dashboard \
  -H "Authorization: Bearer NEW_JWT_TOKEN"
```

## Development

- `make run` - Run everything with Docker
- `make docker-up` - Start database only
- `make run-local` - Run app locally (requires database)
- `make test` - Run tests
- `make sqlc` - Generate SQLC code
- `make migrate` - Run database migrations