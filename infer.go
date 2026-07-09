package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sort"
	"strings"
)

const draft2020 = "https://json-schema.org/draft/2020-12/schema"

// Schema is the subset of JSON Schema produced by the inferrer.
type Schema struct {
	Schema     string             `json:"$schema,omitempty"`
	Type       []string           `json:"type,omitempty"`
	Properties map[string]*Schema `json:"properties,omitempty"`
	Items      *Schema            `json:"items,omitempty"`
	Required   []string           `json:"required,omitempty"`
}

// Infer reads JSONL records and returns a merged draft schema.
func Infer(r io.Reader) (*Schema, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)

	var merged *Schema
	lineNumber := 0
	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		decoder := json.NewDecoder(strings.NewReader(line))
		decoder.UseNumber()
		var value any
		if err := decoder.Decode(&value); err != nil {
			return nil, fmt.Errorf("line %d: %w", lineNumber, err)
		}

		record := inferValue(value)
		if merged == nil {
			merged = record
			continue
		}
		merged = mergeSchemas(merged, record)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if merged == nil {
		return nil, errors.New("no JSON records found")
	}
	merged.Schema = draft2020
	return merged, nil
}

func inferValue(value any) *Schema {
	switch v := value.(type) {
	case nil:
		return &Schema{Type: []string{"null"}}
	case bool:
		return &Schema{Type: []string{"boolean"}}
	case string:
		return &Schema{Type: []string{"string"}}
	case json.Number:
		kind := "integer"
		if strings.ContainsAny(string(v), ".eE") {
			kind = "number"
		}
		return &Schema{Type: []string{kind}}
	case []any:
		schema := &Schema{Type: []string{"array"}}
		for _, item := range v {
			itemSchema := inferValue(item)
			if schema.Items == nil {
				schema.Items = itemSchema
				continue
			}
			schema.Items = mergeSchemas(schema.Items, itemSchema)
		}
		return schema
	case map[string]any:
		schema := &Schema{
			Type:       []string{"object"},
			Properties: make(map[string]*Schema, len(v)),
			Required:   make([]string, 0, len(v)),
		}
		for key, item := range v {
			schema.Properties[key] = inferValue(item)
			schema.Required = append(schema.Required, key)
		}
		sort.Strings(schema.Required)
		return schema
	default:
		return &Schema{}
	}
}

func mergeSchemas(a, b *Schema) *Schema {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}

	merged := &Schema{
		Type: mergeTypes(a.Type, b.Type),
	}
	if len(a.Properties) > 0 || len(b.Properties) > 0 {
		merged.Properties = make(map[string]*Schema)
		for key, schema := range a.Properties {
			merged.Properties[key] = schema
		}
		for key, schema := range b.Properties {
			if existing, ok := merged.Properties[key]; ok {
				merged.Properties[key] = mergeSchemas(existing, schema)
				continue
			}
			merged.Properties[key] = schema
		}
	}
	merged.Required = intersect(a.Required, b.Required)
	merged.Items = mergeSchemas(a.Items, b.Items)
	return merged
}

func mergeTypes(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	for _, item := range a {
		seen[item] = true
	}
	for _, item := range b {
		seen[item] = true
	}
	if seen["integer"] && seen["number"] {
		delete(seen, "integer")
	}
	types := make([]string, 0, len(seen))
	for item := range seen {
		types = append(types, item)
	}
	sort.Strings(types)
	return types
}

func intersect(a, b []string) []string {
	if len(a) == 0 || len(b) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(a))
	for _, item := range a {
		seen[item] = true
	}
	result := make([]string, 0, len(a))
	for _, item := range b {
		if seen[item] {
			result = append(result, item)
		}
	}
	sort.Strings(result)
	return result
}
