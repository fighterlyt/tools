package gorm

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestBackup(t *testing.T) {
	TestDB(t)

	oldDB := NewDBServ(db, &TestBackupStruct{}, ``)

	require.NoError(t, oldDB.AutoMigrate(ctx))

	var (
		count = int64(10)
	)

	for i := int64(0); i < count; i++ {
		data := &TestBackupStruct{
			Base: NewBase(fmt.Sprintf(`%d`, time.Now().Unix()+i), ``),
		}

		if i%2 == 0 {
			data.A = i + 1
		} else {
			data.A = -(i + 1)
		}

		_, err = oldDB.CreateInBatch(ctx, nil, data, 1)
		require.NoError(t, err)
	}

	count, err := BackUP(ctx, db, TestBackupStruct{}, func(db *gorm.DB) *gorm.DB {
		return db.Where(`a>=?`, 0)
	}, 10, func(backupStruct TestBackupStruct) string {
		return backupStruct.Code
	})

	require.NoError(t, err)

	require.EqualValues(t, 5, count)
}

type TestBackupStruct struct {
	*Base
	A int64 `gorm:"column:a"`
}

func (TestBackupStruct) TableName() string {
	return `test_backup`
}
