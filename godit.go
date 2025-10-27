package godit

import (
	"log"
	"reflect"
)

// ErrorHandler is a function type for handling errors that occur during dependency resolution.
// It receives the name of the dependency that failed to resolve and the error.
// The handler is expected to not return normally - it should either panic or exit the program.
// If the handler does return normally, ResolveNamed will panic.
type ErrorHandler func(name string, err error)

var (
	cache = make(map[string]any)

	// Default error handler uses log.Fatalf
	errorHandler ErrorHandler = func(name string, err error) {
		log.Fatalf("failed to provide %q, err: %s", name, err)
	}
)

// Resolve resolves a dependency by type using a factory function.
// The dependency is automatically cached as a singleton based on its type,
// ensuring the factory function is only called once throughout the application's lifetime.
//
// The type name is automatically derived from the generic type parameter T.
// For pointer types like *Database, the name will be "*godit.Database".
// For primitive types like string, the name will be "string".
//
// Usage:
//
//	// Singleton service - only one instance ever created
//	db := Resolve(func() (*Database, error) {
//	    return NewDatabase("postgres://localhost/db")
//	})
//
//	// Subsequent calls return the same cached instance
//	db2 := Resolve(func() (*Database, error) {
//	    return NewDatabase("different-connection")  // This is never called
//	})
//	// db == db2 (same instance)
//
// Behavior:
//   - First call: executes the factory function and caches the result
//   - Subsequent calls: returns the cached instance without calling the factory
//   - Error handling: if the factory returns an error, calls the configured error handler
//   - Thread-safety: not thread-safe; initialize dependencies before spawning goroutines
//
// Factory function requirements:
//   - Must return (T, error) where T is the type to cache
//   - The factory is only called if no cached instance exists
//   - Should not have side effects that depend on being called multiple times
//
// Type name generation:
//   - For *MyType: "*godit.MyType" (or "*package.MyType" if in different package)
//   - For MyType: "godit.MyType"
//   - For int: "int"
//   - For string: "string"
//
// For multiple instances of the same type, use ResolveNamed with different names.
func Resolve[T any](fn func() (T, error)) T {
	var zero T
	typeName := reflect.TypeOf(zero).String()
	return ResolveNamed(typeName, fn)
}

// ResolveNamed resolves a named dependency using a factory function.
// Similar to Resolve, but allows you to explicitly specify a name for caching.
// This is useful when you need multiple instances of the same type, each with different names.
//
// The name parameter is used as the cache key, so different names result in different instances.
// The same name will always return the same cached instance (singleton per name).
//
// Usage:
//
//	// Primary database connection
//	primaryDB := ResolveNamed("primary", func() (*Database, error) {
//	    return NewDatabase("postgres://primary/db")
//	})
//
//	// Replica database connection (same type, different instance)
//	replicaDB := ResolveNamed("replica", func() (*Database, error) {
//	    return NewDatabase("postgres://replica/db")
//	})
//
//	// primaryDB != replicaDB (different instances)
//	// But calling ResolveNamed("primary", ...) again returns the same instance as primaryDB
//
//	// Multiple string values with different names
//	env := ResolveNamed("env", func() (string, error) {
//	    return "production", nil
//	})
//
//	port := ResolveNamed("port", func() (string, error) {
//	    return "8080", nil
//	})
//
// Behavior:
//   - First call with a name: executes factory and caches result under that name
//   - Subsequent calls with same name: returns cached instance, factory not called
//   - Different names: create separate cached instances
//   - Same name, different factory: factory is ignored, cached instance returned
//
// Naming conventions:
//   - Use descriptive names like "primary", "replica", "cache", "logger"
//   - Avoid using the same name for different types (they'll conflict)
//   - Consider using constants for common names to avoid typos
//
// Error handling:
//   - If factory returns an error, the configured error handler is called
//   - Default handler terminates the program with log.Fatalf
//   - Customize with SetErrorHandler for different behavior
//
// Example with a Manager pattern:
//
//	type Manager struct{}
//
//	func (m *Manager) PrimaryCache() *Cache {
//	    return ResolveNamed("primary", func() (*Cache, error) {
//	        return NewCache(100)
//	    })
//	}
//
//	func (m *Manager) SecondaryCache() *Cache {
//	    return ResolveNamed("secondary", func() (*Cache, error) {
//	        return NewCache(200)
//	    })
//	}
func ResolveNamed[T any](name string, fn func() (T, error)) T {
	if c, ok := cache[name]; ok {
		return c.(T)
	}

	m, err := fn()
	if err != nil {
		// Call the configured error handler
		// The handler is expected to either panic or exit the program.
		// If it returns normally, we'll continue and cache the zero value.
		errorHandler(name, err)
		// If we reach here, the error handler returned without panicking
		// This is considered an invalid state - panic to prevent caching the zero value
		panic("error handler returned normally, did not handle the error")
	}

	cache[name] = m
	return m
}

// Get retrieves a previously resolved dependency by its type.
// This function assumes the dependency has already been resolved using Resolve.
// If the dependency has not been resolved, this function will panic.
//
// Get is useful when you need to access a dependency without invoking its factory function.
// It's essentially a type-safe cache lookup.
//
// Usage:
//
//	// First, resolve the dependency
//	db := Resolve(func() (*Database, error) {
//	    return NewDatabase("postgres://localhost/db")
//	})
//
//	// Later, retrieve it without calling the factory
//	db2 := Get[*Database]()  // Returns the same cached instance
//	// db == db2 (same instance)
//
// This is equivalent to calling Resolve again, but Get is more explicit about
// expecting the dependency to already exist and doesn't require a factory function.
//
// Panics if the dependency has not been resolved yet.
// Use Resolve or ResolveNamed to create dependencies before calling Get.
func Get[T any]() T {
	var zero T
	typeName := reflect.TypeOf(zero).String()
	return cache[typeName].(T)
}

// GetNamed retrieves a previously resolved named dependency.
// Similar to Get, but uses an explicit name rather than deriving it from the type.
// This assumes the dependency has already been resolved using ResolveNamed.
//
// If the named dependency has not been resolved, this function will panic.
//
// Usage:
//
//	// First, resolve named dependencies
//	primaryDB := ResolveNamed("primary", func() (*Database, error) {
//	    return NewDatabase("postgres://primary/db")
//	})
//
//	replicaDB := ResolveNamed("replica", func() (*Database, error) {
//	    return NewDatabase("postgres://replica/db")
//	})
//
//	// Later, retrieve them by name
//	p := GetNamed[*Database]("primary")    // Returns the primary DB
//	r := GetNamed[*Database]("replica")    // Returns the replica DB
//
//	// Access primitives by name
//	env := GetNamed[string]("env")
//	port := GetNamed[string]("port")
//
// GetNamed is useful in scenarios where you want to retrieve dependencies
// by their logical name without providing a factory function, making the
// "already initialized" assumption explicit.
//
// Panics if the named dependency has not been resolved yet.
// Use ResolveNamed to create dependencies before calling GetNamed.
func GetNamed[T any](name string) T {
	return cache[name].(T)
}

// SetErrorHandler sets a custom error handler for dependency resolution failures.
// By default, errors are handled by calling log.Fatalf which terminates the program.
// Users can provide their own handler for custom error handling behavior (e.g., logging, panic, return to caller).
func SetErrorHandler(handler ErrorHandler) {
	errorHandler = handler
}
