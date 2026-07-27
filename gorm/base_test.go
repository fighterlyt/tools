package gorm

import (
	"testing"

	"github.com/stretchr/testify/require"
)

type TestStruct struct {
	*Base
	A int `gorm:"column:a;uniqueIndex:deleted,priority:2"`
}

func (TestStruct) TableName() string {
	return `test_struct`
}

func TestComposite(t *testing.T) {
	TestDB(t)

	require.NoError(t, NewDBServ(db, TestStruct{}, `a`).AutoMigrate(ctx))
}
