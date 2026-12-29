package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/candacelabs/go-pg-sqlc-crud/crud"
	pgquery "github.com/pganalyze/pg_query_go/v6"
)

func TestExample(t *testing.T) {
	target := filepath.Join(t.TempDir(), "queries.sql")
	options := crud.Options{UpdateOnly: "resolved", OmitList: "evidence"}
	if err := generate("schema.sql", target, options); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile("generated/schema.crud.sql")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(expected) {
		t.Fatalf("regenerate the example, got:\n%s", got)
	}
	parsed, err := pgquery.Parse(string(got))
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Stmts) != 5 {
		t.Fatalf("got %d statements", len(parsed.Stmts))
	}
}

func TestTableKeyAndDefaults(t *testing.T) {
	tree, err := pgquery.ParseToJSON("CREATE TABLE items (id bigserial, title text, price int, PRIMARY KEY(id));")
	if err != nil {
		t.Fatal(err)
	}
	sql, err := crud.GenerateCRUD(tree)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"INSERT INTO items (title, price)", "VALUES ($1, $2)", "SET title = $2, price = $3", "ORDER BY id DESC"} {
		if !strings.Contains(sql, want) {
			t.Errorf("missing %q in %s", want, sql)
		}
	}
}

func TestInvalidProjection(t *testing.T) {
	for _, input := range []struct {
		schema  string
		options crud.Options
	}{
		{"CREATE TABLE items (id int, value int)", crud.Options{}},
		{"CREATE TABLE items (id int, value int, PRIMARY KEY(id,value))", crud.Options{}},
		{"CREATE TABLE items (id int PRIMARY KEY, value int)", crud.Options{UpdateOnly: "missing"}},
		{"CREATE TABLE items (id int PRIMARY KEY, value int)", crud.Options{OmitList: "id"}},
		{"CREATE TABLE items (id int PRIMARY KEY, value int)", crud.Options{UpdateOnly: "value"}},
	} {
		tree, err := pgquery.ParseToJSON(input.schema)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := input.options.Generate(tree); err == nil {
			t.Errorf("accepted %+v", input)
		}
	}
}
