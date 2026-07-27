package gorm

import (
	"context"
	"encoding/json"
	"strings"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

const (
	jsonType = `json`
)

// JSONEmbed 仅仅是一个用于在Gorm中生成Json对象的结构
type JSONEmbed struct{}

func (JSONEmbed) GormDataType() string {
	return jsonType
}

func (JSONEmbed) GormDBDataType(db *gorm.DB, field *schema.Field) string {
	return DBDataType(db, field)
}

func (JSONEmbed) GormValue(r any) func(_ context.Context, db *gorm.DB) clause.Expr {
	return func(_ context.Context, db *gorm.DB) clause.Expr {
		data, _ := json.Marshal(r)

		if db.Dialector.Name() == mySQL {
			if v, ok := db.Dialector.(*mysql.Dialector); ok && !strings.Contains(v.ServerVersion, "MariaDB") {
				return gorm.Expr("CAST(? AS JSON)", string(data))
			}
		}

		return gorm.Expr("?", string(data))
	}
}
func DBDataType(db *gorm.DB, _ *schema.Field) string {
	switch db.Dialector.Name() {
	case mySQL, "sqlite":
		return "JSON"
	case "postgres":
		return "JSONB"
	}

	return ""
}

const (
	mySQL = `mysql`
)
