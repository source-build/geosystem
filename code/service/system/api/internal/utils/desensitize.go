package utils

func DesensitizeFields(data map[string]interface{}, fields []string) {
	fieldMap := make(map[string]struct{})
	for _, f := range fields {
		fieldMap[f] = struct{}{}
	}

	var traverse func(m map[string]interface{})
	traverse = func(m map[string]interface{}) {
		for k, v := range m {
			if _, ok := fieldMap[k]; ok {
				m[k] = "****"
				continue
			}

			if nested, ok := v.(map[string]interface{}); ok {
				traverse(nested)
			}
		}
	}

	traverse(data)
}
