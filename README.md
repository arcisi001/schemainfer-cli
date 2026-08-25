# schemainfer-cli

`schemainfer-cli` reads newline-delimited JSON records and writes a draft JSON Schema. It is meant for quick inspection of API samples before you hand-edit a schema.

## Quick start

```sh
go run . samples.jsonl --out schema.json
```

If you installed the module:

```sh
go install github.com/arcisi001/schemainfer-cli@latest
```

The output uses JSON Schema draft 2020-12.

## Flags

| Flag | Default | Meaning |
| --- | --- | --- |
| `--out` | `schema.json` | Path for the generated schema. |
| `-h`, `--help` | | Print usage and exit. |

The positional argument is the JSONL file. Flags can come before or after the input path.

Exit status is 0 on success and 1 on usage, read, or write errors.

## Sample input

```json
{"id":1,"name":"alpha","tags":["a"],"active":true}
{"id":2,"name":"beta","tags":["b"]}
```

## Sample output

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "type": ["object"],
  "properties": {
    "active": {"type": ["boolean"]},
    "id": {"type": ["integer"]},
    "name": {"type": ["string"]},
    "tags": {"type": ["array"], "items": {"type": ["string"]}}
  },
  "required": ["id", "name", "tags"]
}
```

## Inference rules

- A field is required only when every record contains it.
- Objects are merged property by property.
- Integer samples become `number` when mixed with decimal samples.
- Empty lines are ignored; an empty file is an error.

## Tests

```sh
go test ./...
```

The tests cover object merging, numeric widening, array items, and empty input.
