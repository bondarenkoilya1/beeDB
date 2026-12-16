package shared

const Man = `NAME
	rdbms – relational database management system

SYNOPSIS
	rdbms <command> <filepath>

COMMANDS
	create-database <filepath>
		Create a new database file.
		Append the .db suffix if missing.

	create-relation <filepath>
		Create a relation in an existing database.
		Currently uses a predefined schema.

	dt <filepath>
		List all relations with their names,
		types and column counts.

OPTIONS
	-h, --help
		Display this help message.

EXAMPLES
	rdbms create-database example
	rdbms create-relation example.db
	rdbms dt example.db
`

const Brief = `rdbms --help`
