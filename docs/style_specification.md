# Golang Momentum SQLite Codebase Style Specification

**Request for Comments:** 1001  
**Category:** Standards Track  
**Updates:** N/A  
**Status:** DRAFT  
**Date:** September 2025  
**Author:** Generated from codebase analysis  

## Abstract

This document defines the coding style, architectural patterns, and development conventions used in the Golang Momentum SQLite codebase. It serves as a specification for consistent development practices and code organization within this full-stack web application framework.

## 1. Introduction

### 1.1 Purpose

This specification establishes standardized conventions for:
- Go code organization and style
- Database access patterns
- HTTP server architecture
- Frontend integration patterns
- Project structure and naming conventions

### 1.2 Scope

This document applies to all Go source code, TypeScript/React frontend code, database migrations, and configuration files within the Golang Momentum SQLite project.

### 1.3 Terminology

- **Domain**: Business logic entities and their associated repositories
- **Internal Package**: Framework-level utilities and abstractions
- **Repository Pattern**: Data access layer abstraction
- **Momentum**: The internal SSR/SPA hybrid framework
- **Collection**: Database connection pool management system

## 2. Project Structure

### 2.1 Root Directory Organization

```
project/
├── app/                    # Application configuration and settings
├── bin/                    # Compiled binaries
├── cmd/                    # Application entry points
├── database/               # Database migrations and collection management
├── domains/                # Business logic and entities
├── http/                   # HTTP server, routes, middleware, responders
├── internal/               # Private framework packages
├── web/                    # Frontend assets and TypeScript code
├── _testbed/               # Development and testing configuration
├── go.mod                  # Go module definition
├── go.sum                  # Go module checksums
└── Makefile               # Build automation
```

### 2.2 Directory Structure Requirements

1. **MUST** separate concerns into distinct top-level directories
2. **SHOULD** use descriptive directory names that indicate their purpose
3. **MUST** keep `internal/` packages private to the module
4. **SHOULD** group related functionality within domain packages

## 3. Go Code Style and Conventions

### 3.1 Package Organization

#### 3.1.1 Package Naming

- **MUST** use lowercase package names
- **MUST** use singular nouns for package names
- **SHOULD** avoid generic names like `util` or `common` at the top level
- **MAY** use compound names with underscores for internal packages

Example:
```go
package user        // CORRECT
package userService // INCORRECT - use user
package utils       // INCORRECT at top level - use internal/utils
```

#### 3.1.2 Import Organization

**MUST** organize imports in three groups separated by blank lines:

1. Standard library imports
2. Third-party imports  
3. Local module imports

Example:
```go
import (
    "context"
    "errors"
    "log/slog"
    "time"

    "github.com/gorilla/mux"
    "github.com/oklog/ulid/v2"

    "corne.dev/boilerplates/go_momentum/app"
    "corne.dev/boilerplates/go_momentum/internal/dblite"
)
```

#### 3.1.3 Import Aliases

- **MUST** use aliases for conflicting package names
- **SHOULD** use meaningful aliases that indicate the package purpose
- **MAY** use short aliases for frequently used packages

Example:
```go
import (
    httpserver "corne.dev/boilerplates/go_momentum/http"
    ctx "corne.dev/boilerplates/go_momentum/internal/context"
)
```

### 3.2 Variable and Constant Declarations

#### 3.2.1 Global Variables

- **MUST** declare global variables in a `var` block at package level
- **SHOULD** initialize global variables in `init()` functions when complex initialization is required
- **MUST** use meaningful names for global variables

Example:
```go
var (
    instance *Config
    mu       sync.RWMutex
)
```

#### 3.2.2 Constants

- **MUST** use `const` blocks for related constants
- **SHOULD** use typed constants for enum-like values
- **MUST** use PascalCase for exported constants

Example:
```go
type Environment string
type SessionMode string

const (
    DevelopmentEnvironment Environment = "development"
    StagingEnvironment     Environment = "staging"
    ProductionEnvironment  Environment = "production"

    SessionModeFile SessionMode = "file"
)
```

### 3.3 Function and Method Conventions

#### 3.3.1 Function Organization

**MUST** organize functions within files using comment separators:

```go
// ###################################################
// #                 Constructors
// ###################################################

func NewUser() *User {
    return &User{
        Type: UserTypeUser,
    }
}

// ###################################################
// #                   User Funcs
// ###################################################

func (u *User) FullName() string {
    return u.FirstName + " " + u.LastName
}
```

#### 3.3.2 Constructor Pattern

- **MUST** provide `New*()` constructors for structs
- **SHOULD** provide `NewEmpty*()` constructors when zero-value initialization is needed
- **MUST** return pointers from constructors for mutable structs

Example:
```go
func NewUser() *User {
    return &User{
        Type: UserTypeUser,
    }
}

func NewEmptyUser() *User {
    return &User{}
}
```

#### 3.3.3 Error Handling

- **MUST** return errors as the last return value
- **SHOULD** wrap errors with context using `fmt.Errorf()`
- **MUST** define package-level error variables for common errors

Example:
```go
var (
    ErrAffectedMoreRowsThanExpected = errors.New("affected more rows than expected")
)

func (ur *UserRepository) StoreUser(transaction *sql.Tx, user *User) error {
    if err := user.Validate(); err != nil {
        return fmt.Errorf("user validation failed: %w", err)
    }
    // ...
}
```

### 3.4 Struct Definitions

#### 3.4.1 Field Organization

- **MUST** group related fields together
- **SHOULD** place ID fields first
- **SHOULD** place timestamp fields last
- **MUST** include struct tags for serialization

Example:
```go
type User struct {
    ID                 string // Ulid v2 string representation
    Locale             string
    Type               UserType
    ContactPersonID    string
    RoleID             string
    EMail              string
    EMailVerifiedAt    time.Time
    FirstName          string
    LastName           string
    Password           string
    // ... other fields
    CreatedAt          time.Time
    CreatedBy          string
    DeletedAt          *time.Time
    DeletedBy          string
}
```

#### 3.4.2 Struct Tags

- **MUST** include appropriate struct tags for database and serialization
- **SHOULD** use `toml` tags for configuration structs
- **MAY** include validation tags for input validation

## 4. Domain Layer Architecture

### 4.1 Domain Package Structure

Each domain package **MUST** contain:

```
domains/example/
├── example.go              # Entity definition and business logic
├── example_repository.go   # Data access methods
└── example_validation.go   # Validation logic (optional)
```

### 4.2 Entity Patterns

#### 4.2.1 Entity Definition

- **MUST** use ULID v2 for entity IDs
- **MUST** include audit fields (CreatedAt, CreatedBy, DeletedAt, DeletedBy)
- **SHOULD** use custom types for enums and states

Example:
```go
type User struct {
    ID        string    // Ulid v2 string representation
    // ... business fields
    CreatedAt time.Time
    CreatedBy string
    DeletedAt *time.Time
    DeletedBy string
}
```

#### 4.2.2 Repository Pattern

- **MUST** create separate repository structs for data access
- **MUST** accept database connections in repository constructors
- **SHOULD** organize repository methods into logical groups using comments

Example:
```go
type UserRepository struct {
    db *dblite.Database
}

func NewUserRepository(db *dblite.Database) UserRepository {
    return UserRepository{db: db}
}

// ###################################################
// #                 Finding Users
// ###################################################

func (ur *UserRepository) FindUserByID(userID string) (*User, error) {
    return ur.querySingle(`SELECT * FROM users WHERE id = ? LIMIT 1;`, userID)
}
```

## 5. HTTP Layer Architecture

### 5.1 HTTP Package Structure

```
http/
├── server.go              # Server configuration and setup
├── middleware/            # Custom middleware components
├── responders/            # Error and response handlers
├── routes/                # Route definitions and handlers
└── session/               # Session management
```

### 5.2 Route Organization

#### 5.2.1 Route Registration

- **MUST** use `init()` functions to register routes
- **SHOULD** organize routes by logical grouping
- **MUST** use the registration pattern for modularity

Example:
```go
func init() {
    RegisterRoute(func(router *mux.Router) {
        router.HandleFunc("", httputil.RedirectHandler(301, "/")).Methods(http.MethodGet)
        router.HandleFunc("/", handleIndex).
            Metadata("", "").
            Methods(http.MethodGet).
            Name("index")
    })
}
```

#### 5.2.2 Handler Functions

- **MUST** follow the standard `http.HandlerFunc` signature
- **SHOULD** use descriptive handler function names with `handle` prefix
- **MUST** handle errors appropriately within handlers

### 5.3 Middleware Patterns

#### 5.3.1 Middleware Structure

- **MUST** implement middleware as `func(http.Handler) http.Handler`
- **SHOULD** use closure pattern for middleware with configuration
- **MUST** handle panics and errors within middleware

#### 5.3.2 Request Context Enhancement

- **SHOULD** add request-specific data to context
- **MUST** use typed context keys to avoid collisions
- **SHOULD** provide helper functions to extract context values

Example:
```go
func InitializeRequestMiddleware(next http.Handler) http.Handler {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        id := ulid.Make().String()
        r = httputil.RequestAddContextValues(r, map[any]any{
            constants.RequestIdentifierContextKey: id,
        })
        next.ServeHTTP(w, r)
    })
}
```

## 6. Database Layer Patterns

### 6.1 Database Collection Management

- **MUST** use the collection pattern for database lifecycle management
- **SHOULD** implement connection pooling through collections
- **MUST** handle database loading and unloading properly

### 6.2 Migration System

#### 6.2.1 Migration Organization

```
database/migrations/
├── platform/              # Platform-wide schema migrations
│   ├── 0_seed_platform_schema.go
│   └── shared.go
└── tenant/                # Tenant-specific schema migrations
    ├── 0_seed_tenant_schema.go
    └── shared.go
```

#### 6.2.2 Migration Definition

- **MUST** use sequential numbering for migration files
- **MUST** implement migrations using the migration framework
- **SHOULD** include rollback functionality where possible

Example:
```go
func init() {
    Migrations.Register(dblite.NewMigration(func(tx *sql.Tx) error {
        _, err := tx.Exec(`
            CREATE TABLE IF NOT EXISTS users (
                id TEXT PRIMARY KEY,
                -- ... field definitions
            );
        `)
        return err
    }))
}
```

### 6.3 Database Query Patterns

- **MUST** use parameterized queries to prevent SQL injection
- **SHOULD** use helper methods for common query patterns
- **MUST** handle database transactions properly

## 7. Internal Package Architecture

### 7.1 Internal Package Organization

```
internal/
├── context/               # Context utilities and extensions
├── dblite/               # Database abstraction layer
├── httputil/             # HTTP utilities and helpers
├── locksmith/            # Concurrency and caching utilities
├── momentum/             # SSR/SPA framework
└── utils/                # General utility functions
```

### 7.2 Package Design Principles

- **MUST** provide clean abstractions for complex functionality
- **SHOULD** use functional options pattern for configuration
- **MUST** maintain backward compatibility within internal APIs

### 7.3 Locksmith Concurrency Patterns

- **MUST** use generics for type-safe concurrent data structures
- **SHOULD** provide functional options for configuration
- **MUST** implement proper cleanup and resource management

Example:
```go
func NewCache[K comparable, V any](opts ...Option[K, V]) *Cache[K, V] {
    cache := &Cache[K, V]{
        capacity: 100,
        cache:    make(map[K]*list.Element),
        lruList:  list.New(),
    }

    for _, opt := range opts {
        opt(cache)
    }

    return cache
}
```

## 8. Frontend Integration

### 8.1 Build System

- **MUST** use Vite for frontend build tooling
- **SHOULD** configure proper asset paths for development and production
- **MUST** support hot module replacement in development

### 8.2 React/TypeScript Patterns

#### 8.2.1 Component Organization

```
web/src/js/
├── App.tsx               # Main application component
├── Main.tsx              # Application entry point
├── components/           # Reusable components
├── internal/             # Internal utilities
├── layouts/              # Layout components
├── momentum/             # Framework integration
└── pages/                # Page components
```

#### 8.2.2 State Management

- **MUST** use React Query for server state management
- **SHOULD** configure appropriate cache times for queries
- **MAY** use React Context for application-wide state

### 8.3 Asset Management

- **MUST** use the Vite proxy middleware for development
- **SHOULD** serve static assets through appropriate handlers
- **MUST** configure proper asset paths for production builds

## 9. Configuration Management

### 9.1 Configuration Structure

- **MUST** use TOML format for configuration files
- **SHOULD** support environment-specific configurations
- **MUST** implement configuration hot-reloading

### 9.2 Configuration Patterns

#### 9.2.1 Type-Safe Configuration

- **MUST** define struct types for all configuration sections
- **SHOULD** use custom types for configuration enums
- **MUST** provide validation for configuration values

Example:
```go
type Config struct {
    Environment Environment    `toml:"environment"`
    Database    DatabaseConfig `toml:"database"`
    Server      ServerConfig   `toml:"server"`
    Frontend    FrontendConfig `toml:"frontend"`
}
```

#### 9.2.2 Configuration Loading

- **MUST** implement singleton pattern for global configuration
- **SHOULD** provide thread-safe access to configuration
- **MUST** handle configuration file watching for hot-reload

## 10. Error Handling and Logging

### 10.1 Logging Standards

- **MUST** use structured logging with `log/slog`
- **SHOULD** include request context in log messages
- **MUST** use appropriate log levels (Info, Error, Debug, Warn)

Example:
```go
slog.Info("[Initialize] Loading configuration...", "path", *configPath)
slog.Error("[Database] Error while initializing", "error", err.Error())
```

### 10.2 Error Patterns

- **MUST** define package-level error variables for common errors
- **SHOULD** wrap errors with additional context
- **MUST** handle errors appropriately at each layer

## 11. Testing Conventions

### 11.1 Test Organization

- **SHOULD** place test files adjacent to source files
- **MUST** use `_test.go` suffix for test files
- **SHOULD** organize tests by functionality

### 11.2 Test Patterns

- **SHOULD** use table-driven tests for multiple test cases
- **MUST** test error conditions and edge cases
- **SHOULD** use test fixtures for complex test data

## 12. Security Considerations

### 12.1 Authentication and Authorization

- **MUST** use secure password hashing (Argon2)
- **SHOULD** implement rate limiting for authentication endpoints
- **MUST** validate user input at all layers

### 12.2 Database Security

- **MUST** use parameterized queries for all database operations
- **SHOULD** implement proper access controls
- **MUST** handle sensitive data appropriately

## 13. Performance Guidelines

### 13.1 Database Performance

- **MUST** configure SQLite with appropriate PRAGMA settings
- **SHOULD** use database connection pooling
- **MUST** implement proper indexing strategies

### 13.2 HTTP Performance

- **SHOULD** implement response compression
- **MUST** use appropriate caching strategies
- **SHOULD** implement request rate limiting

## 14. Deployment and Build

### 14.1 Build Automation

- **MUST** provide Makefile for common build tasks
- **SHOULD** support development and production build modes
- **MUST** include database migration execution in deployment

### 14.2 Development Workflow

- **SHOULD** support hot-reloading for both backend and frontend
- **MUST** provide clear development setup instructions
- **SHOULD** use appropriate development tools and flags

## 15. Compliance and Standards

### 15.1 Code Quality

- **MUST** pass `go vet` and `go fmt` checks
- **SHOULD** maintain test coverage above 80%
- **MUST** document exported functions and types

### 15.2 Documentation

- **MUST** provide clear package documentation
- **SHOULD** include usage examples in documentation
- **MUST** maintain up-to-date README files

## 16. References

- Go Code Review Comments: https://github.com/golang/go/wiki/CodeReviewComments
- Effective Go: https://golang.org/doc/effective_go
- Go Standards Project Layout: https://github.com/golang-standards/project-layout

## Appendix A: Code Examples

This appendix contains complete code examples demonstrating the patterns described in this specification. [Examples would be included here in a full implementation]

## Appendix B: Migration Guide

Guidelines for migrating existing code to conform to this specification. [Migration guide would be included here in a full implementation]
