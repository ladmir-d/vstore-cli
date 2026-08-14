package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
)

const usageText = `vstore stores small float vectors in a JSON file.

Usage:
  vstore [flags] <command> [arguments]

Commands:
  put <id> <vector.json>   Add or replace a vector.
  get <id>                 Print one vector as JSON.
  search <vector.json>     Print nearest vectors by cosine similarity.
  list                     Print stored ids.
  delete <id>              Remove a vector.

Flags:
  -store string   store file (default "vstore.json")
  -k int          number of search results (default 5)
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "vstore:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("vstore", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	storePath := fs.String("store", "vstore.json", "path to store file")
	k := fs.Int("k", 5, "number of search results")
	fs.Usage = func() {
		fmt.Fprint(os.Stderr, usageText)
	}
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	if len(rest) == 0 {
		fs.Usage()
		return errors.New("missing command")
	}
	store, err := LoadStore(*storePath)
	if err != nil {
		return err
	}
	switch rest[0] {
	case "put":
		if len(rest) != 3 {
			return errors.New("put needs an id and a vector file")
		}
		vec, err := ReadVectorFile(rest[2])
		if err != nil {
			return err
		}
		if err := store.Put(rest[1], vec); err != nil {
			return err
		}
		if err := store.Save(); err != nil {
			return err
		}
		fmt.Printf("stored %s with %d dimensions\n", rest[1], len(vec))
	case "get":
		if len(rest) != 2 {
			return errors.New("get needs an id")
		}
		vec, ok := store.Get(rest[1])
		if !ok {
			return fmt.Errorf("id %q not found", rest[1])
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		return enc.Encode(vec)
	case "search":
		if len(rest) != 2 {
			return errors.New("search needs a vector file")
		}
		query, err := ReadVectorFile(rest[1])
		if err != nil {
			return err
		}
		matches, err := store.Search(query, *k)
		if err != nil {
			return err
		}
		for _, match := range matches {
			fmt.Printf("%s\t%.6f\n", match.ID, match.Score)
		}
	case "list":
		if len(rest) != 1 {
			return errors.New("list takes no arguments")
		}
		for _, id := range store.List() {
			fmt.Println(id)
		}
	case "delete":
		if len(rest) != 2 {
			return errors.New("delete needs an id")
		}
		if !store.Delete(rest[1]) {
			return fmt.Errorf("id %q not found", rest[1])
		}
		if err := store.Save(); err != nil {
			return err
		}
		fmt.Printf("deleted %s\n", rest[1])
	default:
		return fmt.Errorf("unknown command %q", rest[0])
	}
	return nil
}
