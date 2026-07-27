package gorm

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
)

type Map[T comparable, V any] map[T]V

//revive:disable:confusing-naming

func (m Map[T, V]) Value() (driver.Value, error) {
	return json.Marshal(m)
}

func (m Map[T, V]) GormDataType() string {
	return jsonType
}

func (m *Map[T, V]) Scan(data any) error {
	switch v := data.(type) {
	case []byte:
		return json.Unmarshal(v, m)
	case string:
		return json.NewDecoder(strings.NewReader(v)).Decode(m)
	default:
		return fmt.Errorf(`不支持的类型[%s]`, reflect.TypeOf(data).String())
	}
}

func (m *Map[T, V]) Delete(needDelete func(T, V) bool) {
	for key, value := range *m {
		if needDelete(key, value) {
			delete(*m, key)
		}
	}
}

func (m *Map[T, V]) Keys() []T {
	var (
		keys = make([]T, len(*m))
	)

	for key := range *m {
		keys = append(keys, key)
	}

	return keys
}

//revive:enable:confusing-naming
