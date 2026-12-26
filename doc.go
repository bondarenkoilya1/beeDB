package shared

const Man = `NAME
    beeDB – SQL database engine

SYNOPSIS
    beeDB create-database <path>
    beeDB <file.db> "<SQL statement>"
    beeDB <file.db> d
    beeDB <file.db> dt <table>

COMMANDS
    create-database creates a new file, adding .db if missing.
    d lists tables. dt shows the columns of one table.

SQL
    CREATE TABLE name (column type, ...)
        Supported types are INTEGER, TEXT and BOOL.
        Names and keywords are case-insensitive. Use ASCII letters,
        digits and underscores. The first character cannot be a digit.
        Column names must be unique.

    INSERT INTO name (column, ...) VALUES (value, ...)
        Checks one row and prints its values in schema order.
        Row persistence is not implemented yet.
        Use single quotes for text and double an embedded apostrophe.

    Quote the entire statement as one argument. The final semicolon is optional.
    SELECT, UPDATE, DELETE and DROP TABLE currently support parsing only.

OPTIONS
    -h, --help    Display this help message.

EXAMPLES
    beeDB create-database example
    beeDB example.db "CREATE TABLE users (id INTEGER, name TEXT, active BOOL);"
    beeDB example.db "INSERT INTO users (id, name, active) VALUES (1, 'Alex', true);"
    beeDB example.db d
    beeDB example.db dt users
`

const Brief = `beeDB --help`
