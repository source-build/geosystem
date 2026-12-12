package dbtable

import "strings"

func MySQL(name string) string {
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
}

func Postgres(name string) string {
	return "\"" + strings.ReplaceAll(name, "\"", "\"\"") + "\""
}
