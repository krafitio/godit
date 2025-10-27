# godit

A minimal dependency injection library for Go with automatic singleton caching.

## Features

- **Singleton pattern** - Dependencies are automatically cached and reused
- **Type-safe** - Leverages Go generics for compile-time safety
- **Zero configuration** - Works out of the box with sensible defaults
- **Named dependencies** - Support multiple instances of the same type
- **Custom error handling** - Configurable error handling for initialization failures

## Installation

```bash
go get github.com/krafitio/godit
```

## Quick Start

### Basic Usage

```go
package main

import (
    "github.com/krafitio/godit"
)

type Database struct {
    ConnectionString string
}

func NewDatabase(dsn string) (*Database, error) {
    return &Database{ConnectionString: dsn}, nil
}

func main() {
    // Resolve dependency - automatically cached by type
    db := godit.Resolve(func() (*Database, error) {
        return NewDatabase("postgres://localhost/db")
    })

    // Subsequent calls return the same instance
    db2 := godit.Resolve(func() (*Database, error) {
        return NewDatabase("different-connection") // Never called
    })

    // db == db2 (same instance)
}
```

### Manager Pattern

```go
type Manager struct{}

func (m *Manager) Database() *Database {
    return godit.Resolve(func() (*Database, error) {
        return NewDatabase("postgres://localhost/db")
    })
}

func (m *Manager) Logger() *Logger {
    return godit.Resolve(func() (*Logger, error) {
        return NewLogger("info")
    })
}
```

### Named Dependencies

Use `ResolveNamed` when you need multiple instances of the same type:

```go
// Primary database
primaryDB := godit.ResolveNamed("primary", func() (*Database, error) {
    return NewDatabase("postgres://primary/db")
})

// Replica database
replicaDB := godit.ResolveNamed("replica", func() (*Database, error) {
    return NewDatabase("postgres://replica/db")
})

// primaryDB != replicaDB (different instances)
// But same name returns same instance:
p := godit.ResolveNamed("primary", ...) // Returns primaryDB
```

### Retrieving Dependencies

```go
// After resolving, you can retrieve dependencies without a factory function
db := godit.Get[*Database]()

// Or by name
primaryDB := godit.GetNamed[*Database]("primary")
```

### Custom Error Handling

```go
// Default behavior terminates the program with log.Fatalf
// You can customize it:

godit.SetErrorHandler(func(name string, err error) {
    log.Printf("Failed to initialize %s: %v", name, err)
    panic(err)
})
```

## API Reference

### `Resolve[T any](fn func() (T, error)) T`

Resolves a dependency by type using a factory function. The dependency is automatically cached as a singleton based on its type.

**Example:**

```go
db := godit.Resolve(func() (*Database, error) {
    return NewDatabase("dsn")
})
```

### `ResolveNamed[T any](name string, fn func() (T, error)) T`

Resolves a named dependency using a factory function. Useful for multiple instances of the same type.

**Example:**

```go
cache := godit.ResolveNamed("primary", func() (*Cache, error) {
    return NewCache(100)
})
```

### `Get[T any]() T`

Retrieves a previously resolved dependency by its type. Panics if not resolved.

**Example:**

```go
db := godit.Get[*Database]()
```

### `GetNamed[T any](name string) T`

Retrieves a previously resolved named dependency. Panics if not resolved.

**Example:**

```go
db := godit.GetNamed[*Database]("primary")
```

### `SetErrorHandler(handler ErrorHandler)`

Sets a custom error handler for dependency resolution failures.

**Example:**

```go
godit.SetErrorHandler(func(name string, err error) {
    log.WithFields(log.Fields{
        "dependency": name,
        "error": err.Error(),
    }).Fatal("Failed to resolve dependency")
})
```

## Complete Example

```go
package main

import (
    "errors"
    "log"

    "github.com/krafitio/godit"
)

type Database struct {
    DSN string
}

func NewDatabase(dsn string) (*Database, error) {
    if dsn == "" {
        return nil, errors.New("dsn cannot be empty")
    }
    return &Database{DSN: dsn}, nil
}

type UserService struct {
    DB *Database
}

func NewUserService(db *Database) (*UserService, error) {
    return &UserService{DB: db}, nil
}

type Manager struct{}

func (m *Manager) Database() *Database {
    return godit.ResolveNamed("db", func() (*Database, error) {
        return NewDatabase("postgres://localhost/mydb")
    })
}

func (m *Manager) UserService() *UserService {
    return godit.Resolve(func() (*UserService, error) {
        return NewUserService(m.Database())
    })
}

func main() {
    manager := &Manager{}

    // Services are lazily initialized on first access
    userService := manager.UserService()

    log.Printf("Database: %s", userService.DB.DSN)
}
```

## Thread Safety

Currently, the package is **not thread-safe**. Dependencies should be initialized before spawning goroutines. For thread-safe concurrent access, consider using `sync.RWMutex` or `sync.Map` (see package documentation for details).
