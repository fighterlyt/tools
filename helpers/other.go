package helpers

import (
	"os"
	"reflect"
	"strings"

	"github.com/pkg/errors"
)

func IsLocal() bool {
	return os.Getenv(`local`) != ``
}

func JsonTagToField(data any, delimeter string) (tags map[string]string, err error) {
	if delimeter == `` {
		delimeter = `.`
	}
	return jsonTagToFieldGeneric(data, ``)
}

func jsonTagToFieldGeneric(data any, prefix string) (tags map[string]string, err error) {
	value, is := IsStruct(data)

	if !is {
		return nil, errors.New(`必须传入对象或者指向对象的指针`)
	}

	tags = make(map[string]string, value.Elem().NumField())

	for i := 0; i < value.Elem().NumField(); i++ {
		field := value.Elem().Type().Field(i)

		if field.Anonymous && field.IsExported() {
			subFields, err := jsonTagToFieldGeneric(value.Elem().Field(i).Interface(), prefix)

			if err != nil {
				return nil, err
			}

			tags = CombineMap(subFields, tags)
		}

		jsonTag := field.Tag.Get("json")

		if field.IsExported() && jsonTag != `` {
			tags[joins(`.`, prefix, strings.Split(jsonTag, `,`)[0])] = field.Name
		}
	}

	return tags, nil
}

/*
IsStruct 是否为 struct 或者执行 struct的指针
参数:
*	data           	any          	数据
返回值:
*	pointerToStruct	reflect.Value	指针对应值
*	is             	bool         	是否
*/
func IsStruct[T any](data T) (pointerToStruct reflect.Value, is bool) {
	value := reflect.ValueOf(data)

	if value.Kind() == reflect.Struct {
		return reflect.ValueOf(&data).Elem(), true
	}

	if value.Kind() == reflect.Ptr && value.Elem().Kind() == reflect.Struct {
		return value, true
	}

	return value, false
}

func joins(delimiter string, fields ...string) string {
	fields = Remove(fields, func(s string) bool {
		return s == ``
	})

	return strings.Join(fields, delimiter)
}
