<p align="center">
  <img src="./beeDB.png" alt="beeDB" width="640">
</p>

## Quick start

From the repository root, build the CLI and run one SQL statement per invocation.

```sh
go build -o ./beeDB ./cmd
./beeDB create-database example
./beeDB example.db "CREATE TABLE users (name text, age integer, active bool);"
./beeDB example.db d
./beeDB example.db dt users
./beeDB example.db "INSERT INTO users (age, name, active) VALUES (21, 'Alex, O''Neil', true);"
```

`CREATE TABLE` saves the schema in the system catalog. `INSERT` validates a single
row and prints values in column order. Row persistence is pending.
The parser also recognizes `SELECT`, `UPDATE`, `DELETE` and `DROP TABLE`.
Their execution is pending.

See [SQL grammar](internal/sql/grammar.ebnf) and [example scripts](scripts/sql).
