package gorm

import (
	"fmt"
	"strings"

	"github.com/fighterlyt/tools/helpers"
	"github.com/pkg/errors"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

const (
	CreateFieldDesc = `create_at desc`
)

type IndexItem struct {
	Key    string
	Fields []string
	Unique bool
}

const (
	uniquePostfix   = `_unique`
	uniqueIndex     = ` UNIQUE INDEX `
	index           = ` INDEX `
	createIndexTmpl = "CREATE %s %s ON `%s`(%s)"
)

// CreateIndexArgument 创建索引参数
type CreateIndexArgument struct {
	tabler    schema.Tabler
	tableName string
	indexName string
	fields    []string
	unique    bool
}

/*
NewCreateIndexArgument 新建创建索引参数
参数:
* tableName             string                表名
*	tabler              	schema.Tabler       	表
*	unique              	bool                	是否唯一
*	indexName           	string              	索引名
*	fields              	[]string            	字段
返回值:
*	argument	            *CreateIndexArgument	参数
* err                   error                 错误
*/
func NewCreateIndexArgument(tableName string, tabler schema.Tabler, unique bool, indexName string, fields ...string) (argument *CreateIndexArgument, err error) { //nolint:lll
	argument = &CreateIndexArgument{
		tableName: tableName,
		tabler:    tabler,
		unique:    unique,
		indexName: indexName,
		fields:    fields,
	}

	if err = argument.validate(); err != nil {
		return nil, err
	}

	return argument, nil
}

func (c *CreateIndexArgument) validate() error {
	if c.indexName == `` {
		return errors.New(`索引名称不能为空`)
	}

	if len(c.fields) == 0 {
		return fmt.Errorf(`字段不能为空`)
	}

	if c.tabler == nil && c.tableName == `` {
		return errors.New(`tabler和tableName 不能同时为空`)
	}

	if c.tabler != nil && c.tableName != `` {
		return errors.New(`tabler和tableName 不能同时存在`)
	}

	return nil
}
func (c *CreateIndexArgument) buildSQL() string {
	var (
		indexKind = index
	)

	if c.unique {
		indexKind = uniqueIndex
	}

	return fmt.Sprintf(createIndexTmpl, indexKind, c.indexName, c.TableName(), strings.Join(c.fields, `,`))
}

func (c CreateIndexArgument) TableName() string {
	if c.tabler != nil {
		return c.tabler.TableName()
	}

	return c.tableName
}

func (c *CreateIndexArgument) Execute(db *gorm.DB) error {
	return CreateIndex(db, c)
}
func CreateIndex(db *gorm.DB, argument *CreateIndexArgument) error {
	if argument == nil || db == nil {
		return errors.New(`参数不能为空`)
	}

	if db.Migrator().HasIndex(argument.TableName(), argument.indexName) {
		return nil
	}

	if err := db.Exec(argument.buildSQL()).Error; err != nil && !strings.Contains(err.Error(), `already exist `) {
		return errors.Wrap(err, `创建唯一索引`)
	}

	return nil
}

/*
BatchCreateIndex 批量创建索引
参数:
*	db    	*gorm.DB     	参数1
*	tabler	schema.Tabler	参数2
*	fields	...string    	参数3
返回值:
*	error 	error        	返回值1
*/
func BatchCreateIndex(db *gorm.DB, tabler schema.Tabler, fields ...string) error {
	return BatchCreateIndexGeneric(db, tabler, DeletedField, fields...)
}

func BatchCreateIndexGeneric(db *gorm.DB, tabler schema.Tabler, withField string, fields ...string) error {
	for _, field := range fields {
		item := IndexItem{
			Key:    field + uniquePostfix,
			Fields: []string{field, withField},
			Unique: true,
		}

		if strings.Contains(field, `,`) {
			item.Fields = strings.Split(field, `,`)
			item.Key = strings.Join(item.Fields, `_`) + uniquePostfix
			item.Fields = append(item.Fields, withField)
		}

		index, err := NewCreateIndexArgument(``, tabler, item.Unique, item.Key, item.Fields...)

		if err != nil {
			return errors.Wrapf(err, `创建索引参数[%s]`, item.Key)
		}
		// 创建索引
		if err = CreateIndex(db, index); err != nil {
			return errors.Wrapf(err, `创建[%s]索引`, item.Key)
		}
	}

	return nil
}

const (
	UniqueSuffix = `*unique`
)

func BatchCreateIndexGenericWithUnique(db *gorm.DB, tabler schema.Tabler, withField string, fields ...string) error {
	for _, field := range fields {
		item := IndexItem{
			Key:    field + uniquePostfix,
			Unique: strings.HasSuffix(field, UniqueSuffix),
		}

		field = strings.TrimSuffix(field, UniqueSuffix)

		item.Fields = []string{field, withField}

		item.Fields = helpers.Remove(item.Fields, func(s string) bool {
			return s == ``
		})

		if strings.Contains(field, `,`) {
			item.Fields = strings.Split(field, `,`)
			item.Key = strings.Join(item.Fields, `_`) + uniquePostfix
			if withField != `` {
				item.Fields = append(item.Fields, withField)
			}
		}

		index, err := NewCreateIndexArgument(``, tabler, item.Unique, item.Key, item.Fields...)

		if err != nil {
			return errors.Wrapf(err, `创建索引参数[%s]`, item.Key)
		}
		// 创建索引
		if err = CreateIndex(db, index); err != nil {
			return errors.Wrapf(err, `创建[%s]索引`, item.Key)
		}
	}

	return nil
}
