package gorm

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/fighterlyt/helpers/dict"
	"github.com/fighterlyt/helpers/gormLogger"
	"github.com/fighterlyt/tools/tracing"

	"github.com/pkg/errors"
	"go.opentelemetry.io/otel/attribute"
	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

var (
	getDBS func(string) (*gorm.DB, bool)
)

func SetGetDBS(fn func(string) (*gorm.DB, bool)) {
	getDBS = fn
}

// DBServ 公共的db服务
type DBServ struct {
	db          *gorm.DB      // gorm db
	model       schema.Tabler // 对象
	module      string        // 模块名，用于输出日志
	skipUpgrade bool          // 是否跳过升级，调试使用
	Resolver
}

/*
NewDBServ 生成
参数:
*	db     	*gorm.DB     	gorm db
*	model  	schema.Tabler	表对应的对象
*	module 	string       	模块名，用于日志输出，需要和构建mysql Logger时指定级别中的元素对应
返回值:
*	*DBServ	*DBServ      	服务
*/
func NewDBServ(db *gorm.DB, model schema.Tabler, module string) *DBServ {
	return &DBServ{
		db:     db,
		model:  model,
		module: module,
	}
}
func (d *DBServ) SetSKipUpgrade(skip bool) {
	d.skipUpgrade = skip
}

func (d *DBServ) Upgrade(ctx context.Context) error {
	upgradeModel, ok := d.model.(UpgradeModel)

	if !ok {
		return nil
	}

	var (
		processed bool
		err       error
	)

	if d.skipUpgrade {
		return nil
	}

	if processed, err = d.upgradeType(ctx, upgradeModel); err != nil {
		return errors.Wrap(err, `类型变化错误`)
	}

	if !processed {
		if err = d.upgradeData(ctx, upgradeModel); err != nil {
			return errors.Wrap(err, `数据升级错误`)
		}
	}

	return nil
}

func (d *DBServ) GetBySelf(ctx context.Context, tx *gorm.DB, filter Scope, strict bool) (data any, err error) {
	data = reflect.New(reflect.Indirect(reflect.ValueOf(d.model)).Type()).Interface()

	err = d.Get(ctx, tx, filter, strict, &data)

	if err != nil {
		return nil, err
	}

	return data, nil
}
func (d DBServ) hasUpgradeRecord(ctx context.Context, tabler schema.Tabler, version string) (has bool, err error) {
	var (
		filter = func(db *gorm.DB) *gorm.DB {
			return db.Where(`table_name =? and version= ?`, tabler.TableName(), version)
		}

		count int64
	)

	if count, err = d.countWithModel(ctx, &upgradeLog{}, nil, filter); err != nil {
		return false, errors.Wrap(err, `查询`)
	}

	return count > 0, nil
}

func ensureUpdates(updates map[string]any) map[string]any {
	if updates == nil {
		return map[string]any{}
	}

	return updates
}
func (d DBServ) upgradeData(ctx context.Context, upgradeModel UpgradeModel) error {
	// 1.过滤需要转换的数据
	var (
		filter = func(db *gorm.DB) *gorm.DB {
			return db.Where(`version != ? or version is null`, upgradeModel.Version())
		}
		slice      = makeSlice(d.model)
		err        error
		code       string
		updates    map[string]any
		rows       int64
		sliceValue reflect.Value
		begin      = time.Now().Unix()
	)

	if _, err = d.List(ctx, nil, filter, false, &slice); err != nil {
		return errors.Wrap(err, `查询`)
	}
	// 2. 运算

	sliceValue = reflect.ValueOf(slice)

	for i := 0; i < sliceValue.Len(); i++ {
		item := sliceValue.Index(i)

		if code, updates, err = item.Interface().(UpgradeModel).UpgradeData(ctx); err != nil {
			return errors.Wrap(err, `计算错误`)
		}

		updates = ensureUpdates(updates)

		updates[`version`] = upgradeModel.Version()

		if rows, err = d.Edit(ctx, nil, ScopeCode(``, code, true), updates); err != nil {
			return errors.Wrapf(err, `[%s]更新失败`, code)
		}

		if rows != 1 {
			return fmt.Errorf(`%s 更新数据为0`, code)
		}
	}

	log := newUpgradeLog(d.model.TableName(), upgradeModel.Version(), begin, time.Now().Unix(), int64(sliceValue.Len()))

	if err = d.db.Model(&upgradeLog{}).Create(log).Error; err != nil {
		return errors.Wrap(err, `更新表`)
	}

	return nil
}

func copyDifferent(old, newData reflect.Value, updates map[string]any) {
	var (
		t = old.Type()
	)

	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		println(t.Field(i).Name)

		if !field.IsExported() { // 非导出，不处理
			println(`非导出`)
			continue
		}

		if field.Anonymous { // 匿名
			println(`匿名`)
			copyEmbed(newData, old, i)
		}

		fieldName := getGormFieldName(field)

		if fieldName == `` {
			continue
		}

		if value, exist := updates[fieldName]; exist {
			copyFieldFromValue(newData, reflect.ValueOf(value), i)
			continue
		}

		copyField(newData, old, i)
	}
}

func copyEmbed(newData, old reflect.Value, i int) {
	field := newData.Elem().Field(i)

	if old.Type().Kind() == reflect.Ptr {
		old = old.Elem()
	}

	if field.Kind() == reflect.Pointer {
		if field.IsNil() {
			field.Set(reflect.ValueOf(old.Field(i).Interface()))
		} else {
			field.Elem().Set(reflect.ValueOf(old.Field(i).Elem().Interface()))
		}
	} else {
		field.Set(reflect.ValueOf(old.Field(i).Interface()))
	}
}

func copyFieldFromValue(newData, oldData reflect.Value, index int) {
	var (
		field = newData.Elem().Field(index)
	)

	if field.Kind() == reflect.Pointer {
		field = field.Elem()
		oldData = oldData.Elem()
	}

	println(newData.Type().Elem().Field(index).Name, field.CanAddr(), field.CanSet(), field.Type().Kind().String())

	if newData.Elem().Field(index).Kind() == reflect.Pointer {
		newData.Elem().Field(index).Set(reflect.ValueOf(oldData))
		return
	}

	field.Set(oldData)
}
func copyField(newData, oldData reflect.Value, index int) {
	var (
		field    = newData.Elem().Field(index)
		oldValue reflect.Value
	)

	if oldData.Kind() == reflect.Pointer {
		oldData = oldData.Elem()
	}

	if index >= 0 {
		oldValue = oldData.Field(index)
	} else {
		oldValue = oldData
	}

	println(newData.Type().Elem().Field(index).Name, field.CanAddr(), field.CanSet(), field.Type().Kind().String())

	if newData.Elem().Field(index).Kind() == reflect.Pointer {
		newData.Elem().Field(index).Set(reflect.ValueOf(oldValue))
		return
	}

	field.Set(oldValue)
}

func getGormFieldName(field reflect.StructField) string {
	gormTag := field.Tag.Get(`gorm`)
	tags := strings.Split(gormTag, `;`)

	for j := range tags {
		tagField := strings.Split(tags[j], `:`)

		if tagField[0] == `column` {
			return tagField[1]
		}
	}

	return ``
}

const (
	UpgradeTemp = `upgrade_temp`
)

func (d *DBServ) oldName() string {
	return fmt.Sprintf(`%s_%s_%d`, d.model.TableName(), `bak`, time.Now().Unix())
}

func (d *DBServ) upgradeType(ctx context.Context, upgradeModel UpgradeModel) (process bool, err error) {
	var (
		upToModel = upgradeModel.UpgradeType()
		processed int
		begin     = time.Now().Unix()
	)

	if upToModel == nil { // 类型不变
		return false, nil
	}

	// 1. 建新表
	if err = d.db.AutoMigrate(upToModel.Wrap()); err != nil {
		return false, errors.Wrap(err, `创建临时表`)
	}

	// 2. 转换数据

	if processed, err = d.upgradeDataWithType(ctx, upgradeModel); err != nil {
		return false, errors.Wrap(err, `更换类型`)
	}

	if processed == 0 {
		return true, nil
	}
	// 3. 旧表改名称

	if err = d.rename(d.model.TableName(), d.oldName()); err != nil {
		return false, errors.Wrap(err, `旧表改名称`)
	}

	// 4. 临时表 改名称

	if err = d.rename(UpgradeTemp, d.model.TableName()); err != nil {
		return false, errors.Wrap(err, `新表改名称`)
	}

	log := newUpgradeLog(d.model.TableName(), upgradeModel.Version(), begin, time.Now().Unix(), int64(processed))

	if err = d.db.Model(&upgradeLog{}).Create(log).Error; err != nil {
		return false, errors.Wrap(err, `更新表`)
	}

	return true, nil
}

func (d *DBServ) rename(oldName, newName string) error {
	return d.db.Exec(fmt.Sprintf(`RENAME TABLE %s TO %s;`, oldName, newName)).Error
}

func (d DBServ) AutoMigrate(ctx context.Context) (err error) {
	var (
		hasUpgrade    bool
		span, subSpan tracing.Span
		subContext    context.Context
		db            = d.GetDB(ctx, nil)
	)

	ctx, span = tracing.Start(ctx, d.model.TableName())

	defer span.End(err, nil)

	_, subSpan = tracing.Start(ctx, `创建升级表`)

	err = db.AutoMigrate(upgradeLog{})

	subSpan.End(err, nil)

	if err != nil {
		return errors.Wrap(err, `创建升级表`)
	}

	subContext, subSpan = tracing.Start(ctx, `判断是否需要升级`)

	hasUpgrade, err = d.needUpgradeModel(subContext)

	subSpan.End(err, map[string]attribute.Value{
		`是否需要升级`: attribute.BoolValue(!hasUpgrade),
	})

	if err != nil {
		return err
	}

	if !hasUpgrade && !d.skipUpgrade {
		subContext, subSpan = tracing.Start(ctx, `升级`)

		err = d.Upgrade(subContext)

		subSpan.End(err, nil)

		if err != nil {
			return errors.Wrap(err, `upgrade`)
		}
	}

	return nil
}

func (d DBServ) needUpgradeModel(ctx context.Context) (hasUpgrade bool, err error) {
	var (
		upgradeModel, ok = d.model.(UpgradeModel)
		migrated         = false
		db               = d.GetDB(ctx, d.db)
	)

	if ok {
		if hasUpgrade, err = d.hasUpgradeRecord(ctx, d.model, upgradeModel.Version()); err != nil {
			return false, errors.Wrap(err, `判断有无升级`)
		}

		if hasUpgrade {
			err = d.db.AutoMigrate(upgradeModel.UpgradeType())
			migrated = true
		}
	}

	if !migrated {
		err = db.AutoMigrate(d.model)
	}

	if err != nil {
		return false, errors.Wrap(err, `migrate`)
	}

	return hasUpgrade, nil
}

/*
GetDB 获取db,如果传入的db==nil,那么使用默认的db,会同时封装一下进行日志输出
参数:
*	ctx     	context.Context	上下文
*	db      	*gorm.DB       	db
返回值:
*	*gorm.DB	*gorm.DB       	返回的db
*/
func (d DBServ) GetDB(ctx context.Context, db *gorm.DB) *gorm.DB {
	if db == nil {
		db = d.db
	}

	dbName := d.Resolver.GetName(ctx, ``)

	if dbName != `` && getDBS != nil {
		newDB, _ := getDBS(dbName)
		if newDB != nil {
			db = newDB
		}
	}

	return db.WithContext(context.WithValue(ctx, gormLogger.ModuleKey, d.module))
}

func (d DBServ) GetDBWithModel(ctx context.Context, db *gorm.DB) *gorm.DB {
	db = d.GetDB(ctx, db)

	return db.Model(d.model)
}

/*
LogicDelete  逻辑删除,将数据库中的`id_del`<-1
参数:
*	ctx   	context.Context	上下文
*	db    	*gorm.DB       	数据库db,为空表示使用默认的
*	filter	Scope  	条件过滤
返回值:
*	error 	error          	错误
*/
func (d DBServ) LogicDelete(ctx context.Context, db *gorm.DB, filter Scope) error {
	_, err := d.Edit(ctx, db, filter, Delete(nil))

	return err
}

/*
LogicDeleteWithRows  逻辑删除,将数据库中的`id_del`<-1
参数:
*	ctx   	context.Context	上下文
*	db    	*gorm.DB       	数据库db,为空表示使用默认的
*	filter	Scope  	条件过滤
返回值:
*	error 	error          	错误
*/
func (d DBServ) LogicDeleteWithRows(ctx context.Context, db *gorm.DB, filter Scope) (rows int64, err error) {
	return d.Edit(ctx, db, filter, Delete(nil))
}

func (d DBServ) Delete(ctx context.Context, db *gorm.DB, filter Scope) error {
	return d.GetDB(ctx, db).Scopes(filter).Delete(d.model).Error
}

func (d DBServ) DeleteWithRows(ctx context.Context, db *gorm.DB, filter Scope) (int64, error) {
	result := d.GetDB(ctx, db).Scopes(filter).Delete(d.model)

	return result.RowsAffected, result.Error
}

/*
Edit 编辑
参数:
*	ctx    	context.Context       	上下文
*	db     	*gorm.DB              	数据库db,为空表示使用默认的
*	filter 	Scope         	        条件
*	updates	map[string]any	        更新
返回值:
*	rows   	int64                 	修改行数
*	err    	error                 	错误
*/
func (d DBServ) Edit(ctx context.Context, db *gorm.DB, filter Scope, updates map[string]any) (rows int64, err error) {
	db = d.GetDB(ctx, db).Model(d.model)

	result := db.Scopes(filter).Updates(updates)

	return result.RowsAffected, result.Error
}

func (d *DBServ) EditWithRowsCheck(ctx context.Context, db *gorm.DB, filter Scope, updates map[string]any, errorWrap, rowsWrap string) error {
	var (
		err  error
		rows int64
	)

	if rows, err = d.Edit(ctx, db, filter, updates); err != nil {
		return errors.Wrap(err, errorWrap)
	}

	if rows == 0 {
		return errors.New(rowsWrap)
	}

	return nil
}

func (d DBServ) editWithName(ctx context.Context, db *gorm.DB, filter Scope, updates map[string]any, name string) (rows int64, err error) {
	db = d.GetDB(ctx, db).Table(name)

	result := db.Scopes(filter).Updates(updates)

	return result.RowsAffected, result.Error
}

/*
CreateInBatch 批量创建
参数:
*	ctx      	context.Context	上下文
*	db       	*gorm.DB       	数据库db,为空表示使用默认的
*	records  	any    	        记录,可以为数组或者单例
*	batchSize	int            	批量数量
返回值:
*	rows     	int64          	更新条数
*	err      	error          	错误
*/
func (d DBServ) CreateInBatch(ctx context.Context, db *gorm.DB, records any, batchSize int) (rows int64, err error) {
	db = d.GetDB(ctx, db)

	result := db.CreateInBatches(records, batchSize)

	return result.RowsAffected, result.Error
}

func (d DBServ) createInBatchWithName(ctx context.Context, name string, db *gorm.DB, records any, batchSize int) (rows int64, err error) {
	db = d.GetDB(ctx, db)

	db = db.Table(name)

	result := db.CreateInBatches(records, batchSize)

	return result.RowsAffected, result.Error
}

func (d DBServ) Count(ctx context.Context, db *gorm.DB, filter Scope, distinct ...string) (count int64, err error) {
	db = d.GetDB(ctx, db)

	if filter != nil {
		db = db.Scopes(filter)
	}

	db = db.Model(d.model)

	if len(distinct) > 0 {
		db = db.Distinct(SliceToSliceAny(distinct)...)
	}

	if err = db.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

func (d DBServ) countWithModel(ctx context.Context, model schema.Tabler, db *gorm.DB, filter Scope, distinct ...string) (count int64, err error) { //nolint:lll
	db = d.GetDB(ctx, db)

	if filter != nil {
		db = db.Scopes(filter)
	}

	db = db.Model(model)

	if len(distinct) > 0 {
		db = db.Distinct(SliceToSliceAny(distinct)...)
	}

	if err = db.Count(&count).Error; err != nil {
		return 0, err
	}

	return count, nil
}

func (d DBServ) List(ctx context.Context, db *gorm.DB, filter Scope, needCount bool, records any) (count int64, err error) {
	var (
		span tracing.Span
	)

	ctx, span = tracing.Start(ctx, d.model.TableName()+`.List`)
	defer span.End(err, map[string]attribute.Value{
		`获取总数量`: attribute.BoolValue(needCount),
		`总数量`:   attribute.Int64Value(count),
	})

	db = d.GetDB(ctx, db)

	if filter != nil {
		db = db.Scopes(filter)
	}

	db = db.Find(records)

	if db.Error != nil {
		return 0, errors.Wrap(db.Error, `查询`)
	}

	if !needCount {
		return 0, nil
	}

	if err = db.Limit(-1).Offset(-1).Count(&count).Error; err != nil {
		return 0, errors.Wrap(err, `计数`)
	}

	return count, nil
}

func (d DBServ) ListWithSum(ctx context.Context, db *gorm.DB, filter Scope, needCount bool, records any, groupBy string, sumFields ...string) (count int64, err error) {
	var (
		span       tracing.Span
		statements = make([]string, 0, len(sumFields))
	)

	ctx, span = tracing.Start(ctx, d.model.TableName()+`.List`)
	defer span.End(err, map[string]attribute.Value{
		`获取总数量`: attribute.BoolValue(needCount),
		`总数量`:   attribute.Int64Value(count),
	})

	db = d.GetDB(ctx, db)

	filter = ChainScope(filter, func(db *gorm.DB) *gorm.DB {
		return db.Group(groupBy)
	})

	if filter != nil {
		db = db.Scopes(filter)
	}

	for _, field := range sumFields {
		statements = append(statements, fmt.Sprintf(`COALESCE(sum(%s),0) as %s `, field, field))
	}

	if len(statements) != 0 {
		db = db.Select(statements)
	}

	db = db.Find(records)

	if db.Error != nil {
		return 0, errors.Wrap(db.Error, `查询`)
	}

	if !needCount {
		return 0, nil
	}

	if err = db.Limit(-1).Offset(-1).Count(&count).Error; err != nil {
		return 0, errors.Wrap(err, `计数`)
	}

	return count, nil
}

func (d DBServ) Pluck(ctx context.Context, db *gorm.DB, filter Scope, needCount, distinct bool, column string, pluck any) (count int64, err error) { //nolint:lll
	db = d.GetDB(ctx, db).Model(d.model)

	if filter != nil {
		db = db.Scopes(filter)
	}

	if distinct {
		db = db.Distinct()
	}

	db = db.Pluck(column, pluck)

	if db.Error != nil {
		return 0, errors.Wrap(db.Error, `查询`)
	}

	if !needCount {
		return 0, nil
	}

	if err = db.Limit(-1).Offset(-1).Count(&count).Error; err != nil {
		return 0, errors.Wrap(err, `计数`)
	}

	return count, nil
}

func (d DBServ) Sum(ctx context.Context, db *gorm.DB, filter Scope, record any, sumFields ...string) error {
	return d.SumWithSelect(ctx, db, filter, record, sumFields, nil, nil, ``)
}

func (d DBServ) SumWithCount(ctx context.Context, db *gorm.DB, filter Scope, records any, countField string, sumFields ...string) error {
	return d.SumWithSelect(ctx, db, filter, records, sumFields, nil, nil, countField)
}

func scopesNotEmpty(db *gorm.DB, scope Scope) *gorm.DB {
	if scope == nil {
		return db
	}

	return db.Scopes(scope)
}
func (d DBServ) SumWithSelect(ctx context.Context, db *gorm.DB, filter Scope, record any, sumFields, selectFields, groupBy []string, countField string) error { //nolint:lll
	db = d.GetDB(ctx, db)

	if len(sumFields) == 0 {
		return nil
	}

	statements := make([]string, 0, len(sumFields))

	for _, field := range sumFields {
		statements = append(statements, fmt.Sprintf(`COALESCE(sum(%s),0) as %s `, field, field))
	}

	for _, field := range selectFields {
		statements = append(statements, fmt.Sprintf(`%s as %s`, field, field))
	}

	if countField != `` {
		statements = append(statements, fmt.Sprintf(`sum(1) as %s`, countField))
	}

	if len(statements) != 0 {
		db = db.Select(statements)
	}

	for _, groupField := range groupBy {
		db = db.Group(groupField)
	}

	db = scopesNotEmpty(db, filter)

	if err := db.Model(d.model).Scan(record).Error; err != nil {
		return err
	}

	if data, ok := record.(callbacks.AfterFindInterface); ok {
		if err := data.AfterFind(db); err != nil {
			return errors.Wrap(err, `afterFind`)
		}
	}

	return nil
}

func (d DBServ) Get(ctx context.Context, db *gorm.DB, filter Scope, strict bool, record any) error {
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	if filter != nil {
		db = db.Scopes(filter)
	}

	var (
		err error
	)

	if err = db.First(record).Error; err != nil {
		if !strict && errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}

		return errors.Wrap(err, `查询`)
	}

	return nil
}

func (d DBServ) GetWithSelect(ctx context.Context, db *gorm.DB, filter Scope, strict bool, record any, selectFields ...string) error {
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	if filter != nil {
		db = db.Scopes(filter)
	}

	var (
		err        error
		statements []string
	)

	for _, field := range selectFields {
		statements = append(statements, fmt.Sprintf(`%s as %s`, field, field))
	}

	if len(statements) != 0 {
		db = db.Select(statements)
	}

	if err = db.First(record).Error; err != nil {
		if !strict && errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}

		return errors.Wrap(err, `查询`)
	}

	return nil
}
func (d DBServ) FirstOrCreate(ctx context.Context, tx *gorm.DB, filter Scope, record any) (created bool, err error) {
	tx = d.GetDB(ctx, tx)

	if filter != nil {
		tx = tx.Scopes(filter)
	}

	result := tx.FirstOrCreate(record)

	return result.RowsAffected != 0, result.Error
}
func (d DBServ) GetWithNotFound(ctx context.Context, db *gorm.DB, filter Scope, strict bool, record any, notFound string) error {
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	if filter != nil {
		db = db.Scopes(filter)
	}

	var (
		err error
	)

	if err = db.First(record).Error; err != nil {
		if strict && errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New(notFound)
		}

		return nil
	}

	return nil
}

func (d DBServ) Fetch(ctx context.Context, db *gorm.DB, argument *ListArgument, records any) (count int64, err error) {
	db = d.GetDB(ctx, db)

	if argument.Query != nil {
		db = db.Scopes(argument.Query)
	}

	if argument.Order != `` {
		db = db.Order(argument.Order)
	}

	db = db.Model(d.model)

	if argument.Pre != nil {
		db = db.Scopes(argument.Pre)
	}

	db = db.Find(records)

	if db.Error != nil {
		return 0, errors.Wrap(db.Error, `查询`)
	}

	if !argument.NeedCount {
		return 0, nil
	}

	if err = db.Limit(-1).Offset(-1).Count(&count).Error; err != nil {
		return 0, errors.Wrap(err, `计数`)
	}

	return count, nil
}

func (d DBServ) Upsert(ctx context.Context, db *gorm.DB, onConflict clause.OnConflict, create any) error {
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	return db.Clauses(onConflict).Create(create).Error
}

func (d DBServ) UpsertWithChanged(ctx context.Context, db *gorm.DB, onConflict clause.OnConflict, create any) (change int64, err error) {
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	result := db.Clauses(onConflict).Create(create)

	return result.RowsAffected, result.Error
}

/*
UpsertGeneric 基础化的upsert
参数:
*	ctx         	context.Context	上下文
*	db          	*gorm.DB       	事务
*	uniqueFields	[]string       	唯一字段
*	create      	Updates        	数据
返回值:
*	error       	error          	错误
*/
func (d DBServ) UpsertGeneric(ctx context.Context, db *gorm.DB, uniqueFields []string, create Updates) error {
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	var (
		columns = make([]clause.Column, 0, len(uniqueFields))
	)

	for _, uniqueField := range uniqueFields {
		columns = append(columns, clause.Column{Name: uniqueField})
	}

	return db.Clauses(clause.OnConflict{
		Columns:   columns,
		DoUpdates: clause.Assignments(create.GormUpdates()),
	}).CreateInBatches(create, 1).Error
}
func (d DBServ) BatchInsertWhenNonExist(ctx context.Context, db *gorm.DB, records any, batchSize int) error {
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	return db.Clauses(clause.OnConflict{
		DoNothing: true,
	}).CreateInBatches(records, batchSize).Error
}

func (d DBServ) UpsertGenericWithChanged(ctx context.Context, db *gorm.DB, uniqueFields []string, create Updates) (changed int64, err error) { //nolint:lll
	ctx = context.WithValue(ctx, gormLogger.IgnoreErrorKey, gorm.ErrRecordNotFound)

	db = d.GetDB(ctx, db)

	var (
		columns = make([]clause.Column, 0, len(uniqueFields))
	)

	for _, uniqueField := range uniqueFields {
		columns = append(columns, clause.Column{Name: uniqueField})
	}

	result := db.Clauses(clause.OnConflict{
		Columns:   columns,
		DoUpdates: clause.Assignments(create.GormUpdates()),
	}).CreateInBatches(create, 1)

	return result.RowsAffected, result.Error
}

type Updates interface {
	GormUpdates() map[string]any
}

// Resolver 用来解决具体使用的 db 问题
type Resolver struct {
	ConnectionPool *dict.Dict[string, gorm.ConnPool]
}

func (r Resolver) Name() string {
	return `everest:db_resolver`
}

func (Resolver) SetName(ctx context.Context, name string) context.Context {
	return context.WithValue(ctx, dbNameKey, name)
}

func (Resolver) GetName(ctx context.Context, defaultName string) string {
	value := ctx.Value(dbNameKey)

	if value == nil {
		return defaultName
	}

	if dbName, ok := value.(string); ok && dbName != `` {
		return dbName
	}

	return defaultName
}

type DBNameKey string

const (
	dbNameKey DBNameKey = "db"
)
