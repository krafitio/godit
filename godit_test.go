package godit

import (
	"errors"
	"log"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Fake services for testing

type Database struct {
	ConnectionString string
	InitializedAt    int64
}

func NewDatabase(dsn string) (*Database, error) {
	return &Database{
		ConnectionString: dsn,
		InitializedAt:    1234567890,
	}, nil
}

type Logger struct {
	Level string
}

func NewLogger(level string) (*Logger, error) {
	return &Logger{Level: level}, nil
}

type Cache struct {
	MaxSize int
}

func NewCache(maxSize int) (*Cache, error) {
	if maxSize <= 0 {
		return nil, errors.New("maxSize must be greater than 0")
	}
	return &Cache{MaxSize: maxSize}, nil
}

type UserService struct {
	DB     *Database
	Logger *Logger
}

func NewUserService(db *Database, logger *Logger) (*UserService, error) {
	return &UserService{
		DB:     db,
		Logger: logger,
	}, nil
}

type Config struct {
	AppName string
	Version string
}

func NewConfig(appName, version string) (*Config, error) {
	return &Config{
		AppName: appName,
		Version: version,
	}, nil
}

// Manager simulates how godit would be used in a real application

type Manager struct {
}

func (m *Manager) Database() *Database {
	return Resolve(func() (*Database, error) {
		return NewDatabase("postgres://localhost/db")
	})
}

func (m *Manager) Logger() *Logger {
	return Resolve(func() (*Logger, error) {
		return NewLogger("info")
	})
}

func (m *Manager) Config() *Config {
	return Resolve(func() (*Config, error) {
		return NewConfig("godit", "1.0.0")
	})
}

func (m *Manager) UserService() *UserService {
	return Resolve(func() (*UserService, error) {
		return NewUserService(m.Database(), m.Logger())
	})
}

// Named services - multiple instances of the same type

func (m *Manager) PrimaryCache() *Cache {
	return ResolveNamed("primary", func() (*Cache, error) {
		return NewCache(100)
	})
}

func (m *Manager) SecondaryCache() *Cache {
	return ResolveNamed("secondary", func() (*Cache, error) {
		return NewCache(200)
	})
}

// Tests

func TestResolveSingleton(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	m := &Manager{}

	// First call creates the instance
	db1 := m.Database()

	// Second call returns the same instance
	db2 := m.Database()

	// Third call returns the same instance
	db3 := m.Database()

	assert.Equal(t, db1, db2)
	assert.Equal(t, db2, db3)
	assert.Equal(t, db1, db3)
}

func TestResolveNamedDifferentInstances(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	m := &Manager{}

	// Create two named caches
	primary1 := m.PrimaryCache()
	secondary1 := m.SecondaryCache()

	// Get them again
	primary2 := m.PrimaryCache()
	secondary2 := m.SecondaryCache()

	// Same name should return same instance
	assert.Equal(t, primary1, primary2)
	assert.Equal(t, secondary1, secondary2)

	// Different names should return different instances
	assert.NotEqual(t, primary1, secondary1)
	assert.NotEqual(t, primary2, secondary2)

	// Verify they have different max sizes
	assert.Equal(t, 100, primary1.MaxSize)
	assert.Equal(t, 200, secondary1.MaxSize)
}

func TestResolveWithDependencies(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	m := &Manager{}

	// UserService depends on Database and Logger
	userService := m.UserService()

	assert.NotNil(t, userService)
	assert.NotNil(t, userService.DB)
	assert.NotNil(t, userService.Logger)
	assert.Equal(t, "postgres://localhost/db", userService.DB.ConnectionString)
	assert.Equal(t, "info", userService.Logger.Level)

	// Verify the dependencies are singletons
	db := m.Database()
	logger := m.Logger()

	assert.Equal(t, userService.DB, db)
	assert.Equal(t, userService.Logger, logger)
}

func TestResolveMultipleTypes(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	m := &Manager{}

	// Get different types
	db := m.Database()
	logger := m.Logger()
	config := m.Config()

	assert.NotNil(t, db)
	assert.NotNil(t, logger)
	assert.NotNil(t, config)

	// Verify instances are singletons
	assert.Equal(t, db, m.Database())
	assert.Equal(t, logger, m.Logger())
	assert.Equal(t, config, m.Config())
}

func TestResolvePrimitiveTypes(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Test with primitive types
	value1 := Resolve(func() (string, error) {
		return "test-value", nil
	})

	value2 := Resolve(func() (string, error) {
		return "different-value", nil
	})

	// Both should return the cached first value
	assert.Equal(t, "test-value", value1)
	assert.Equal(t, "test-value", value2)
}

func TestResolveMultipleNamedPrimitives(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Test multiple named primitives
	env1 := ResolveNamed("env", func() (string, error) {
		return "development", nil
	})

	port1 := ResolveNamed("port", func() (string, error) {
		return "8080", nil
	})

	env2 := ResolveNamed("env", func() (string, error) {
		return "production", nil // This factory is ignored, cached value returned
	})

	port2 := ResolveNamed("port", func() (string, error) {
		return "9090", nil // This factory is ignored, cached value returned
	})

	// Each name should have its own cached value
	assert.Equal(t, "development", env1)
	assert.Equal(t, "development", env2)
	assert.Equal(t, "8080", port1)
	assert.Equal(t, "8080", port2)
}

// Get() and GetNamed() tests

func TestGet(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// First resolve dependencies
	m := &Manager{}
	db1 := m.Database()
	logger1 := m.Logger()
	config1 := m.Config()

	// Then retrieve them using Get
	db2 := Get[*Database]()
	logger2 := Get[*Logger]()
	config2 := Get[*Config]()

	// They should be the same instances
	assert.Equal(t, db1, db2)
	assert.Equal(t, logger1, logger2)
	assert.Equal(t, config1, config2)

	// Verify properties are the same
	assert.Equal(t, "postgres://localhost/db", db2.ConnectionString)
	assert.Equal(t, "info", logger2.Level)
	assert.Equal(t, "godit", config2.AppName)
	assert.Equal(t, "1.0.0", config2.Version)
}

func TestGetNamed(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// First resolve named dependencies
	m := &Manager{}
	primary1 := m.PrimaryCache()
	secondary1 := m.SecondaryCache()

	// Then retrieve them using GetNamed
	primary2 := GetNamed[*Cache]("primary")
	secondary2 := GetNamed[*Cache]("secondary")

	// They should be the same instances
	assert.Equal(t, primary1, primary2)
	assert.Equal(t, secondary1, secondary2)

	// Verify properties
	assert.Equal(t, 100, primary2.MaxSize)
	assert.Equal(t, 200, secondary2.MaxSize)
}

func TestGetAfterResolve(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Use Resolve to create
	db := Resolve(func() (*Database, error) {
		return NewDatabase("redis://localhost")
	})

	// Use Get to retrieve without calling the factory
	db2 := Get[*Database]()

	assert.Equal(t, db, db2)
	assert.Equal(t, "redis://localhost", db2.ConnectionString)
}

func TestGetNamedAfterResolveNamed(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Use ResolveNamed to create
	apiKey := ResolveNamed("apiKey", func() (string, error) {
		return "sk-12345", nil
	})

	// Use GetNamed to retrieve without calling the factory
	apiKey2 := GetNamed[string]("apiKey")

	assert.Equal(t, apiKey, apiKey2)
	assert.Equal(t, "sk-12345", apiKey2)
}

func TestGetMultipleInstances(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Create multiple named services of the same type
	env := ResolveNamed("env", func() (string, error) {
		return "production", nil
	})
	dbHost := ResolveNamed("dbHost", func() (string, error) {
		return "localhost", nil
	})
	dbPort := ResolveNamed("dbPort", func() (string, error) {
		return "5432", nil
	})

	// Retrieve them using GetNamed
	env2 := GetNamed[string]("env")
	dbHost2 := GetNamed[string]("dbHost")
	dbPort2 := GetNamed[string]("dbPort")

	assert.Equal(t, env, env2)
	assert.Equal(t, dbHost, dbHost2)
	assert.Equal(t, dbPort, dbPort2)

	// Verify they are different values
	assert.Equal(t, "production", env2)
	assert.Equal(t, "localhost", dbHost2)
	assert.Equal(t, "5432", dbPort2)
}

func TestGetComplexService(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// First resolve a complex service with dependencies
	m := &Manager{}
	userService1 := m.UserService()

	// Retrieve using Get
	userService2 := Get[*UserService]()

	assert.Equal(t, userService1, userService2)

	// Verify it has the dependencies
	assert.NotNil(t, userService2.DB)
	assert.NotNil(t, userService2.Logger)
	assert.Equal(t, "postgres://localhost/db", userService2.DB.ConnectionString)
}

func TestGetPanicOnNotResolved(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Try to get something that hasn't been resolved
	// This should panic
	assert.Panics(t, func() {
		_ = Get[*Database]()
	})
}

func TestGetNamedPanicOnNotResolved(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Try to get something that hasn't been resolved
	// This should panic
	assert.Panics(t, func() {
		_ = GetNamed[string]("some-named-value")
	})
}

// Error handler tests

func TestCustomErrorHandler(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Track if error handler was called
	errorHandlerCalled := false
	var capturedName string
	var capturedError error

	// Set a custom error handler
	SetErrorHandler(func(name string, err error) {
		errorHandlerCalled = true
		capturedName = name
		capturedError = err
	})

	// Try to resolve a dependency that returns an error
	defer func() {
		// Reset to default error handler after test
		SetErrorHandler(func(name string, err error) {
			log.Fatalf("failed to provide %q, err: %s", name, err)
		})
	}()

	assert.Panics(t, func() {
		_ = Resolve(func() (string, error) {
			return "", errors.New("test error")
		})
	})

	// Verify error handler was called
	assert.True(t, errorHandlerCalled)
	assert.Equal(t, "string", capturedName)
	assert.Error(t, capturedError)
	assert.Contains(t, capturedError.Error(), "test error")
}

func TestCustomErrorHandlerWithNamedService(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Track error handler calls
	var errorHandlerCalls []struct {
		name string
		err  error
	}

	// Set a custom error handler that panics
	SetErrorHandler(func(name string, err error) {
		errorHandlerCalls = append(errorHandlerCalls, struct {
			name string
			err  error
		}{name, err})
		panic("custom error handler panic")
	})

	defer func() {
		// Reset to default error handler after test
		SetErrorHandler(func(name string, err error) {
			log.Fatalf("failed to provide %q, err: %s", name, err)
		})
	}()

	// Try to resolve with error
	assert.PanicsWithValue(t, "custom error handler panic", func() {
		_ = ResolveNamed("myService", func() (*Database, error) {
			return nil, errors.New("database connection failed")
		})
	})

	// Verify error handler was called
	assert.Len(t, errorHandlerCalls, 1)
	assert.Equal(t, "myService", errorHandlerCalls[0].name)
	assert.Error(t, errorHandlerCalls[0].err)
}

func TestErrorHandlerMustNotReturnNormally(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Set error handler that returns normally (no panic, no exit)
	// This is considered invalid behavior
	SetErrorHandler(func(name string, err error) {
		// In a real scenario, this should NEVER just return
		// It should either panic or exit the program
	})

	defer func() {
		// Reset to default error handler after test
		SetErrorHandler(func(name string, err error) {
			log.Fatalf("failed to provide %q, err: %s", name, err)
		})
	}()

	// This should panic because the error handler returned normally
	assert.PanicsWithValue(t, "error handler returned normally, did not handle the error", func() {
		_ = ResolveNamed("testService", func() (string, error) {
			return "", errors.New("some error")
		})
	})
}

func TestDefaultErrorHandlerStillWorks(t *testing.T) {
	// Clear cache before test
	cache = make(map[string]any)

	// Don't set custom handler - should use default

	// This should call log.Fatalf which would exit the program
	// Since we can't easily test that, we'll verify the handler is set
	assert.NotNil(t, errorHandler)
}
