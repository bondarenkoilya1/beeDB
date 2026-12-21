package shared

const Man = `NAME
    beeDB – relational database management system

SYNOPSIS
    beeDB <command> [arguments]

COMMANDS
    create-database <filepath>
       Create a new database file.
       Append the .db suffix if missing.

    create-relation <filepath> <statement>
       Create a relation in an existing database.
       The statement must be a single argument, so quote it
       in the shell (parentheses and ; are special characters).

       Syntax:
          CREATE RELATION <name> (<column> <type>, ...);

       Supported types: INTEGER, TEXT, BOOL.
       Keywords, names and types are case-insensitive.
       Names must start with a letter or _ and contain only
       letters, digits and _. Column names must be unique.

    dt <filepath>
       List all relations with their names,
       types and column counts.

OPTIONS
    -h, --help
       Display this help message.

EXAMPLES
    beeDB create-database example
    beeDB create-relation example.db "CREATE RELATION users (id INTEGER, name TEXT, active BOOL);"
    beeDB dt example.db
`

const Brief = `beeDB --help`
