package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/candacelabs/go-pg-sqlc-crud/crud"
	pgquery "github.com/pganalyze/pg_query_go/v6"
)

func main() {
	if len(os.Args) < 2 || os.Args[1] != "generate" {
		fmt.Fprintln(os.Stderr, "usage: go-pg-sqlc-crud generate -schema FILE -output FILE [options]")
		if len(os.Args) == 2 && (os.Args[1] == "help" || os.Args[1] == "-h" || os.Args[1] == "--help") {
			return
		}
		os.Exit(2)
	}
	flags := flag.NewFlagSet("generate", flag.ExitOnError)
	schema := flags.String("schema", "", "PostgreSQL CREATE TABLE input")
	output := flags.String("output", "", "sqlc query output")
	var options crud.Options
	flags.StringVar(&options.Name, "name", "", "singular query name for a single table")
	flags.StringVar(&options.UpdateOnly, "update-only", "", "comma-separated fields set only by Update and omitted from Create")
	flags.StringVar(&options.OmitList, "omit-list", "", "comma-separated fields omitted from List")
	flags.Parse(os.Args[2:])
	if *schema == "" || *output == "" || flags.NArg() != 0 || filepath.Clean(*schema) == filepath.Clean(*output) {
		flags.Usage()
		os.Exit(2)
	}
	if err := generate(*schema, *output, options); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func generate(schema, output string, options crud.Options) error {
	data, err := os.ReadFile(schema)
	if err != nil {
		return err
	}
	tree, err := pgquery.ParseToJSON(string(data))
	if err != nil {
		return err
	}
	queries, err := options.Generate(tree)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(output), 0755); err != nil {
		return err
	}
	return os.WriteFile(output, []byte(queries), 0644)
}
