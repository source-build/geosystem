package conver

import (
	"reflect"
	"strings"
)

func StructToMapByTag(obj interface{}, tagName string) map[string]interface{} {
	o := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)

	if v.Kind() == reflect.Ptr && !v.IsNil() {
		v = v.Elem()
		o = v.Type()
	}

	if o.Kind() != reflect.Struct {
		return make(map[string]interface{})
	}

	var data = make(map[string]interface{})
	for i := 0; i < o.NumField(); i++ {
		tag := o.Field(i).Tag.Get(tagName)
		if tag == "" || tag == "-" {
			continue
		}

		tagParts := strings.Split(tag, ",")
		fieldName := tagParts[0]

		hasOmitEmpty := false
		for _, part := range tagParts[1:] {
			if part == "omitempty" {
				hasOmitEmpty = true
				break
			}
		}

		fieldValue := v.Field(i)

		if hasOmitEmpty && fieldValue.IsZero() {
			continue
		}

		data[fieldName] = fieldValue.Interface()
	}
	return data
}

func StructToSlice(obj interface{}, tagName string) []interface{} {
	mspRes := StructToMapByTag(obj, tagName)
	str := make([]interface{}, 0)
	for k, v := range mspRes {
		str = append(str, k)
		str = append(str, v)
	}
	return str
}
