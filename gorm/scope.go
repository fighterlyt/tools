package gorm

import (
	"strings"

	"gorm.io/gorm"
)

// Scope mysql查询时的限制条件
type Scope func(db *gorm.DB) *gorm.DB

func ChainScope(scopes ...Scope) Scope {
	return func(db *gorm.DB) *gorm.DB {
		for _, item := range scopes {
			if item != nil {
				db = db.Scopes(item)
			}
		}

		return db
	}
}

func addPrefix(prefix, field string) string {
	if prefix == `` {
		return field
	}

	return strings.Join([]string{prefix, field}, `.`)
}
