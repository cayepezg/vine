package utils

import (
	"encoding/json"
	"log"
)

func StructToString(object interface{}) string {

	var result string

	b, err := json.Marshal(object)
	if err != nil {
		log.Printf("No pude convertir de struct a string: %v", err.Error())
		return result
	}

	return string(b)
}

func StructToEscapedString(object interface{}) string {

	var result string

	b := StructToString(object)

	escaped, err := json.Marshal(b)
	if err != nil {
		log.Printf("No pude convertir de struct a escaped string: %v", err.Error())
		return result
	}

	return string(escaped)
}
