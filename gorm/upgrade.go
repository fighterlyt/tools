package gorm

import (
	"context"
	"fmt"
	"reflect"

	"github.com/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

type UpgradeModel interface {
	Version() string
	UpgradeData(ctx context.Context) (code string, result map[string]any, err error)
	UpgradeType() UpgradeType
}

type UpgradeType interface {
	schema.Tabler
	Wrap() schema.Tabler
}

type Wrap struct {
}

func (w Wrap) TableName() string {
	return UpgradeTemp
}

func makeSlice(data any) any {
	var (
		t = reflect.TypeOf(data)
	)

	result := reflect.MakeSlice(reflect.SliceOf(t), 0, 0)

	return result.Interface()
}

func makePointerSlice(data any) any {
	var (
		t = reflect.TypeOf(data)
	)

	result := reflect.MakeSlice(reflect.SliceOf(reflect.PointerTo(t)), 0, 0)

	return result.Interface()
}

func (d DBServ) upgradeDataWithType(ctx context.Context, upgradeModel UpgradeModel) (processed int, err error) {
	// 1.过滤需要转换的数据
	var (
		filter = func(db *gorm.DB) *gorm.DB {
			return db.Where(`version != ? or version is null`, upgradeModel.Version())
		}
		slice      = makeSlice(d.model)
		sliceValue reflect.Value
		newType    = reflect.TypeOf(upgradeModel.UpgradeType())
	)

	if _, err = d.List(ctx, nil, filter, false, &slice); err != nil {
		return 0, errors.Wrap(err, `查询`)
	}

	// 2. 运算
	sliceValue = reflect.ValueOf(slice)

	if sliceValue.Len() == 0 {
		return 0, nil
	}

	for i := 0; i < sliceValue.Len(); i++ {
		if err = d.upgradeDataWithTypeSingle(ctx, sliceValue.Index(i), newType, upgradeModel.Version()); err != nil {
			return 0, err
		}
	}

	return sliceValue.Len(), nil
}

func (d DBServ) upgradeDataWithTypeSingle(ctx context.Context, item reflect.Value, newType reflect.Type, version string) error {
	// 1.过滤需要转换的数据
	var (
		code    string
		updates map[string]any
		rows    int64
		err     error
	)

	if code, updates, err = item.Interface().(UpgradeModel).UpgradeData(ctx); err != nil {
		return errors.Wrap(err, `计算错误`)
	}

	if updates == nil {
		updates = map[string]any{}
	}

	newData := reflect.New(newType)

	copyDifferent(item, newData, updates)

	if _, err = d.createInBatchWithName(ctx, UpgradeTemp, nil, newData.Interface(), 1); err != nil {
		return errors.Wrap(err, `插入数据`)
	}

	updates[`version`] = version

	if rows, err = d.editWithName(ctx, nil, ScopeCode(``, code, true), updates, UpgradeTemp); err != nil {
		return errors.Wrapf(err, `[%s]更新失败`, code)
	}

	if rows != 1 {
		return fmt.Errorf(`%s 更新数据为0`, code)
	}

	return nil
}

// upgradeLog 升级表
type upgradeLog struct {
	Table   string `gorm:"column:table_name;type:varchar(64);comment:表名"`
	Version string `gorm:"column:version;type:varchar(64);comment:升级到的级别"`
	ID      int64  `gorm:"primaryKey;column:id;autoIncrement" json:"id"`
	Begin   int64  `gorm:"column:begin;comment:升级开始时间"`
	End     int64  `gorm:"column:end;comment:升级结束时间"`
	Count   int64  `gorm:"column:count;comment:升级数据量"`
}

func newUpgradeLog(table, version string, begin, end, count int64) *upgradeLog {
	return &upgradeLog{Table: table, Version: version, Begin: begin, End: end, Count: count}
}

func (upgradeLog) TableName() string {
	return `upgrade_log`
}
