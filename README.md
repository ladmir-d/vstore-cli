# vstore-cli

A small file-backed vector store for RPC endpoint embeddings. Vectors are plain JSON arrays and search uses cosine similarity.

## Quick start

Install from the module path:

```
go install github.com/ladmir-d/vstore-cli@latest
```

Or run from a checkout:

```
go run . -store demo.json list
```

Create two vectors and put them in the store:

```
printf '[0.9,0.1,0.0]\n' > rpc-a.json
printf '[0.2,0.8,0.0]\n' > rpc-b.json
vstore -store demo.json put rpc-a rpc-a.json
vstore -store demo.json put rpc-b rpc-b.json
```

Expected output:

```
stored rpc-a with 3 dimensions
stored rpc-b with 3 dimensions
```

Query with another vector:

```
printf '[1.0,0.0,0.0]\n' > query.json
vstore -store demo.json -k 1 search query.json
```

Sample result:

```
rpc-a   0.993884
```

## Commands

| Command | What it does |
| --- | --- |
| `put <id> <file>` | Add or replace a vector from a JSON array. |
| `get <id>` | Print one vector as JSON. |
| `search <file>` | Rank stored vectors by cosine similarity. |
| `list` | Print stored ids in sorted order. |
| `delete <id>` | Remove one id and save the store. |

Flags must come before the command:

- `-store path` sets the JSON store file. Default: `vstore.json`.
- `-k number` limits search results. Default: `5`.

## Store format

The store is a JSON object with a `records` array. Each record has an `id` and a `vector`. Records are sorted by id when saved, so diffs stay stable.

## How search works

Search skips vectors whose dimension count does not match the query. It then computes cosine similarity and sorts by score, with the id as a tie-breaker. Empty vectors and non-finite numbers are rejected.

## Development

```
go test ./...
go vet ./...
```

The code uses only the Go standard library. There is no database, server, or background process; every command loads and saves the file directly.

## Limits

This is meant for small local sets of vectors. It loads the whole store into memory and scans every matching vector for each search.
