package common

import (
	"reflect"
	"strconv"
	"strings"
)

func ParseToUint(val string) (*uint, error) {
	v, err := strconv.ParseUint(val, 10, strconv.IntSize)
	if err != nil {
		return nil, err
	}

	parsedVal := uint(v)
	return &parsedVal, nil
}

func JsonStructFields(instance any) map[string]string {
	fields := make(map[string]string)
	f := reflect.TypeOf(instance)

	if f.Kind() == reflect.Ptr {
		f = f.Elem()
	}

	for i := 0; i < f.NumField(); i++ {
		fields[strings.Split(f.Field(i).Tag.Get("json"), ",")[0]] = f.Field(i).Name
	}
	return fields
}

