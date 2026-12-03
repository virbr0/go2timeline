// Package registry provides a global parser registry for self-registration.
package registry

import (
	"maps"
	"sync"

	"github.com/go2timeline/go2timeline/pkg/parser"
)

var (
	mu      sync.RWMutex
	parsers = make(map[string]parser.Parser)
)

// Register adds a parser to the global registry.
func Register(p parser.Parser) {
	mu.Lock()
	defer mu.Unlock()

	if _, exists := parsers[p.Name()]; exists {
		panic("parser already registered: " + p.Name())
	}

	parsers[p.Name()] = p
}

// Get returns a parser by name.
func Get(name string) (parser.Parser, bool) {
	mu.RLock()
	defer mu.RUnlock()

	p, ok := parsers[name]

	return p, ok
}

// All returns a copy of all registered parsers.
func All() map[string]parser.Parser {
	mu.RLock()
	defer mu.RUnlock()

	result := make(map[string]parser.Parser, len(parsers))
	maps.Copy(result, parsers)

	return result
}

// Names returns the names of all registered parsers.
func Names() []string {
	mu.RLock()
	defer mu.RUnlock()

	names := make([]string, 0, len(parsers))
	for k := range parsers {
		names = append(names, k)
	}

	return names
}
