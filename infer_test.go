package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestInferMergesObjectRecords(t *testing.T) {
	input := `{"id":1,"name":"alpha","tags":["a"]}
{"id":2,"name":"beta","tags":["b"],"active":true}
`
	schema, err := Infer(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Infer returned error: %v", err)
	}
	if schema.Schema != draft2020 {
		t.Fatalf("schema draft = %q, want %q", schema.Schema, draft2020)
	}
	if got := strings.Join(schema.Type, ","); got != "object" {
		t.Fatalf("root type = %q, want object", got)
	}
	if got := strings.Join(schema.Required, ","); got != "id,name,tags" {
		t.Fatalf("required = %q, want id,name,tags", got)
	}
	if schema.Properties["active"] == nil {
		t.Fatal("active property was not inferred")
	}
	if got := strings.Join(schema.Properties["id"].Type, ","); got != "integer" {
		t.Fatalf("id type = %q, want integer", got)
	}
}

func TestInferMergesNumericTypes(t *testing.T) {
	input := `{"score":1}
{"score":1.5}
`
	schema, err := Infer(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Infer returned error: %v", err)
	}
	if got := strings.Join(schema.Properties["score"].Type, ","); got != "number" {
		t.Fatalf("score type = %q, want number", got)
	}
}

func TestInferArrayItems(t *testing.T) {
	input := `{"values":[1,2]}
{"values":[3,4.5]}
`
	schema, err := Infer(strings.NewReader(input))
	if err != nil {
		t.Fatalf("Infer returned error: %v", err)
	}
	values := schema.Properties["values"]
	if values == nil || values.Items == nil {
		t.Fatal("array item schema was not inferred")
	}
	if got := strings.Join(values.Items.Type, ","); got != "number" {
		t.Fatalf("item type = %q, want number", got)
	}
}

func TestInferRejectsEmptyInput(t *testing.T) {
	_, err := Infer(strings.NewReader("\n\n"))
	if err == nil {
		t.Fatal("Infer accepted empty input")
	}
}

func TestInferOutputMarshals(t *testing.T) {
	schema, err := Infer(strings.NewReader(`{"ok":true}`))
	if err != nil {
		t.Fatalf("Infer returned error: %v", err)
	}
	if _, err := json.Marshal(schema); err != nil {
		t.Fatalf("Marshal returned error: %v", err)
	}
}
