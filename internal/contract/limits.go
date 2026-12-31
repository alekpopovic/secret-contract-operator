package contract

import (
	"bytes"
	"io"
	"strings"
	"sync"

	schema "github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

const maxStructuredBytes = 256 << 10

// Bound work before expanding YAML or validating a JSON document. Never cache inputs.
func bounded(value any, depth int, remaining *int) bool {
	*remaining--
	if depth > 32 || *remaining < 0 {
		return false
	}
	switch v := value.(type) {
	case map[string]any:
		for _, child := range v {
			if !bounded(child, depth+1, remaining) {
				return false
			}
		}
	case []any:
		for _, child := range v {
			if !bounded(child, depth+1, remaining) {
				return false
			}
		}
	case *yaml.Node:
		if v.Kind == yaml.AliasNode {
			return false
		}
		for _, child := range v.Content {
			if !bounded(child, depth+1, remaining) {
				return false
			}
		}
	}
	return true
}

func yamlDocument(data []byte) (any, bool) {
	if len(data) > maxStructuredBytes {
		return nil, false
	}
	d := yaml.NewDecoder(bytes.NewReader(data))
	var root yaml.Node
	nodes := 8192
	if d.Decode(&root) != nil || !bounded(&root, 0, &nodes) || d.Decode(&yaml.Node{}) != io.EOF {
		return nil, false
	}
	var value any
	err := root.Decode(&value)
	return value, err == nil && value != nil
}

var schemas = struct {
	sync.Mutex
	entries map[string]*schema.Schema
}{entries: make(map[string]*schema.Schema)}

func compileSchema(rule string) *schema.Schema {
	schemas.Lock()
	compiled, ok := schemas.entries[rule]
	schemas.Unlock()
	if ok {
		return compiled
	}
	if len(rule) > 8192 {
		return nil
	}
	compiled = buildSchema(rule)
	schemas.Lock()
	if len(schemas.entries) >= 64 {
		clear(schemas.entries)
	}
	schemas.entries[rule] = compiled
	schemas.Unlock()
	return compiled
}

func buildSchema(rule string) *schema.Schema {
	doc, err := schema.UnmarshalJSON(strings.NewReader(rule))
	nodes := 512
	if err != nil || !bounded(doc, 0, &nodes) {
		return nil
	}
	compiler := schema.NewCompiler()
	compiler.UseLoader(offline{})
	const location = "https://schema.invalid/local"
	if compiler.AddResource(location, doc) != nil {
		return nil
	}
	compiled, err := compiler.Compile(location)
	if err != nil {
		return nil
	}
	return compiled
}

// ValidSchema checks only the public contract definition.
func ValidSchema(rule string) bool { return compileSchema(rule) != nil }
