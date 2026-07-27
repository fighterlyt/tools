package gorm

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

// JSONData 一个基础的类型，实现了数据的json处理
type JSONData[T any] struct {
	data T `gorm:"-"`
}

func (g JSONData[T]) Data() T {
	return g.data
}
func (JSONData[T]) GormDataType() string {
	return `json`
}

func (g JSONData[T]) Value() (driver.Value, error) {
	return json.Marshal(g.data)
}

func (g JSONData[T]) MarshalJSON() ([]byte, error) {
	return json.Marshal(g.data)
}

func (g *JSONData[T]) Scan(value any) error {
	g.data = *new(T)

	switch v := value.(type) {
	case []byte:
		return json.Unmarshal(v, &g.data)
	case string:
		return json.NewDecoder(strings.NewReader(v)).Decode(&g.data)
	default:
		return fmt.Errorf(`不支持的类型[%s]`, reflect.TypeOf(value).String())
	}
}

// GormDBDataType gorm db data type
func (JSONData[T]) GormDBDataType(db *gorm.DB, _ *schema.Field) string {
	switch db.Dialector.Name() {
	case "sqlite":
		return jsonType
	case jsonType:
		return jsonType
	case "postgres":
		return "JSONB"
	}

	return ""
}

func (g JSONData[T]) GormValue(_ context.Context, db *gorm.DB) clause.Expr {
	data, _ := g.MarshalJSON()

	if db.Dialector.Name() == mySQL {
		if v, ok := db.Dialector.(*mysql.Dialector); ok {
			if !strings.Contains(v.ServerVersion, "MariaDB") {
				return gorm.Expr("CAST(? AS JSON)", string(data))
			}
			return gorm.Expr(`JSON_EXTRACT(?,'$')`, string(data))
		}
	}

	return gorm.Expr("?", string(data))
}
func (g JSONData[T]) BeforeCreate(tx *gorm.DB) error {
	if data, ok := any(g.data).(callbacks.BeforeCreateInterface); ok {
		return data.BeforeCreate(tx)
	}

	return nil
}

func (g JSONData[T]) BeforeSave(tx *gorm.DB) error {
	if data, ok := any(g.data).(callbacks.BeforeSaveInterface); ok {
		return data.BeforeSave(tx)
	}

	return nil
}

func (g JSONData[T]) BeforeUpdate(tx *gorm.DB) error {
	if data, ok := any(g.data).(callbacks.BeforeUpdateInterface); ok {
		return data.BeforeUpdate(tx)
	}

	return nil
}
func (g JSONData[T]) AfterFind(tx *gorm.DB) error {
	if data, ok := any(g.data).(callbacks.AfterFindInterface); ok {
		return data.AfterFind(tx)
	}

	return nil
}

func NewJSONData[T any](data T) JSONData[T] {
	return JSONData[T]{data: data}
}

type JSONStored struct {
	Original any    `gorm:"-"`
	Text     string `gorm:"-"`
}

func NewJSONStored(original any) *JSONStored {
	return &JSONStored{Original: original}
}

func (JSONStored) GormDBDataType(db *gorm.DB, _ *schema.Field) string {
	switch db.Dialector.Name() {
	case "sqlite":
		return jsonType
	case jsonType:
		return jsonType
	case "postgres":
		return "JSONB"
	}

	return ""
}

func (g JSONStored) GormValue(_ context.Context, db *gorm.DB) clause.Expr {
	data, _ := g.MarshalJSON()

	if db.Dialector.Name() == mySQL {
		if v, ok := db.Dialector.(*mysql.Dialector); ok && !strings.Contains(v.ServerVersion, "MariaDB") {
			return gorm.Expr("CAST(? AS JSON)", string(data))
		}
	}

	return gorm.Expr("?", string(data))
}

func (g *JSONStored) Scan(value any) error {

	switch v := value.(type) {
	case []byte:
		g.Text = string(v)

		return nil
	case string:
		g.Text = v
		return nil
	default:
		return fmt.Errorf(`不支持的类型[%s]`, reflect.TypeOf(value).String())
	}
}

func (JSONStored) GormDataType() string {
	return `json`
}

func (g JSONStored) Value() (driver.Value, error) {
	return json.Marshal(g.Original)
}

func (g JSONStored) MarshalJSON() ([]byte, error) {
	return json.Marshal(g.Original)
}
