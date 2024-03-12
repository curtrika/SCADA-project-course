package main

import (
	"fmt"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"reflect"
)

func main() {
	apiResponse := map[string]string{
		"govno_2": "int64",
		"mocha_2": "string",
	}

	dynamicType := reflect.StructOf([]reflect.StructField{})
	fields := make([]reflect.StructField, 0, len(apiResponse))

	for fieldName, fieldType := range apiResponse {
		var typeOfField reflect.Type

		switch fieldType {
		case "int64":
			typeOfField = reflect.TypeOf(int64(0))
		case "string":
			typeOfField = reflect.TypeOf("")
		case "number":
			typeOfField = reflect.TypeOf(float64(0))
		case "boolean":
			typeOfField = reflect.TypeOf(false)
		default:
			continue
		}

		fieldNameLowCase := cases.Title(language.English)
		fieldNameHighCase := fieldNameLowCase.String(fieldName)
		field := reflect.StructField{
			Name: fieldNameHighCase,
			Type: typeOfField,
			Tag:  reflect.StructTag(fmt.Sprintf(`msgpack:"%s"`, fieldName)),
		}

		fields = append(fields, field)
	}

	dynamicType = reflect.StructOf(fields)

	dynamicInstance := reflect.New(dynamicType).Elem()

	for i := 0; i < dynamicType.NumField(); i++ {
		fmt.Printf("Field %s: %v\n", dynamicType.Field(i).Name, dynamicInstance.Field(i).Interface())
	}
}
