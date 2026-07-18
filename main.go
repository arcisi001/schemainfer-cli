package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "schemainfer:", err)
		os.Exit(1)
	}
}

func run(args []string, stdout io.Writer) error {
	inputPath, outPath, help, err := parseArgs(args)
	if err != nil {
		return err
	}
	if help {
		printUsage(stdout)
		return nil
	}
	file, err := os.Open(inputPath)
	if err != nil {
		return fmt.Errorf("open samples: %w", err)
	}
	defer file.Close()

	schema, err := Infer(file)
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(schema, "", "  ")
	if err != nil {
		return fmt.Errorf("encode schema: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		return fmt.Errorf("write schema: %w", err)
	}
	return nil
}

func parseArgs(args []string) (inputPath, outPath string, help bool, err error) {
	outPath = "schema.json"
	var positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "-h" || arg == "--help":
			help = true
		case arg == "--out" || arg == "-out":
			if i+1 >= len(args) {
				return "", "", false, errors.New("--out needs a path")
			}
			i++
			outPath = args[i]
		case strings.HasPrefix(arg, "--out="):
			outPath = strings.TrimPrefix(arg, "--out=")
		case strings.HasPrefix(arg, "-out="):
			outPath = strings.TrimPrefix(arg, "-out=")
		case strings.HasPrefix(arg, "-"):
			return "", "", false, fmt.Errorf("unknown flag %q", arg)
		default:
			positional = append(positional, arg)
		}
	}
	if help {
		return "", outPath, true, nil
	}
	if len(positional) != 1 {
		return "", "", false, errors.New("expected exactly one samples.jsonl path")
	}
	return positional[0], outPath, false, nil
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "usage: schemainfer samples.jsonl [--out schema.json]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Infer a draft JSON Schema from JSONL sample records.")
}
