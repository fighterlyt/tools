package gorm

import (
	"context"

	"github.com/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

/*
BackUP 备份，将特定的记录移动到新表，新表名称为xxx_bak xxx是原表名称
参数:
*	ctx      	context.Context	上下文
*	db       	*gorm.DB        数据库
*	oldTable 	T              	原始数据类型，注意，必须是struct,不能是指针
*	filter   	Scope          	过滤器，符合条件的记录将会被移动到xxx_bak
*	batchSize	int            	批量数量,>0
*	getCode  	func(T) string 	获取code
返回值:
*	count    	int64          	迁移数量
*	err      	error          	错误
*/
func BackUP[T schema.Tabler](ctx context.Context, db *gorm.DB, oldTable T, filter Scope, batchSize int, getCode func(T) string) (count int64, err error) { //nolint:lll
	var (
		records = makeSlice(oldTable).([]T)
		oldDB   = NewDBServ(db, oldTable, ``)
		newDB   = NewDBServ(db, newBakType(oldTable), ``)
	)

	if err = newDB.AutoMigrate(ctx); err != nil {
		return 0, errors.Wrap(err, `创建新表`)
	}

	for start := 0; ; start += batchSize {
		finalFilter := ChainScope(filter,
			func(db *gorm.DB) *gorm.DB {
				return db.Offset(start)
			},
			Limit(batchSize),
		)

		if _, err = oldDB.List(ctx, nil, finalFilter, false, &records); err != nil {
			return 0, errors.Wrap(err, `查询`)
		}

		count += int64(len(records))

		if err = operate[T](ctx, oldDB, newDB, records, getCode); err != nil {
			return 0, errors.Wrap(err, `操作`)
		}

		if len(records) < batchSize {
			break
		}
	}

	return count, nil
}

func operate[T schema.Tabler](ctx context.Context, db, newDB *DBServ, records any, getCode func(T) string) error {
	var (
		err    error
		slice  = records.([]T)
		slice2 []bakType[T]
		codes  = make([]string, 0, len(slice))
	)

	for i := range slice {
		codes = append(codes, getCode(slice[i]))
		slice2 = append(slice2, *newBakType(slice[i]))
	}

	if err = db.db.Transaction(func(tx *gorm.DB) error {
		if _, err = newDB.CreateInBatch(ctx, tx, slice2, len(slice)); err != nil {
			return errors.Wrap(err, `插入`)
		}

		var (
			deleteScope = ScopeCodes(``, codes...)
		)

		return db.Delete(ctx, tx, deleteScope)
	}); err != nil {
		return errors.Wrap(err, `操作`)
	}

	return nil
}

type bakType[T schema.Tabler] struct {
	Data T `gorm:"embedded"`
}

func newBakType[T schema.Tabler](data T) *bakType[T] {
	return &bakType[T]{Data: data}
}

func (b bakType[T]) TableName() string {
	return b.Data.TableName() + `_bak`
}
