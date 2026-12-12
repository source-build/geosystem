package sqlutil

import (
	"database/sql"
)

func MappingToStruct(rows *sql.Rows) ([]map[string]interface{}, error) {
	column, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	values := make([][]byte, len(column))
	scans := make([]interface{}, len(column))

	for i := range values {
		scans[i] = &values[i]
	}

	results := make([]map[string]interface{}, 0)
	for rows.Next() {
		if err := rows.Scan(scans...); err != nil {
			return nil, err
		}

		row := make(map[string]interface{})
		for k, v := range values {
			key := column[k]
			row[key] = string(v)
		}
		results = append(results, row)
	}

	return results, nil
}
