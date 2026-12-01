package utils

import (
	"reflect"
)

func ConversionModelToResponse[T any](model any, res T) {
	modelVal := reflect.ValueOf(model)
	resVal := reflect.ValueOf(res).Elem()

	for i := 0; i < modelVal.NumField(); i++ {
		field := modelVal.Type().Field(i)
		value := modelVal.Field(i).Interface()
		resField := resVal.FieldByName(field.Name)
		if resField.IsValid() && resField.CanSet() {
			resField.Set(reflect.ValueOf(value))
		}
	}
}

func ConModelToRespArray[T ~[]E, E any, R ~[]S, S any](model T, response *R) {
	for _, val := range model {
		var res S
		ConversionModelToResponse(val, &res)
		*response = append(*response, res)
	}
}
