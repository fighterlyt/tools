package gin

import (
	"context"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"reflect"
	"strings"

	gormHelpers "github.com/fighterlyt/tools/gorm"
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
	"github.com/vmihailenco/msgpack"
	"gorm.io/gorm"
)

// type Scope func(db *gorm.DB) *gorm.DB

// ResponseCode 应答码
type ResponseCode int

const (
	// CodeOk 成功
	CodeOk ResponseCode = iota + 1
	// CodeBindArgumentErr 参数解析
	CodeBindArgumentErr
	// CodeValidateErr 参数校验
	CodeValidateErr
	// CodeServerErr 服务错误
	CodeServerErr
	// CodeInvalidTokenErr Token失效
	CodeInvalidTokenErr
	// CodePermissionErr 没有权限
	CodePermissionErr
)

// Argument 业务参数
type Argument interface {
	Validate() error
}

type Response struct {
	Data any          `json:"data,omitempty"`
	Msg  string       `json:"msg,omitempty"`
	Code ResponseCode `json:"code"`
}

func NewResponse(code ResponseCode, msg string, data any) *Response {
	return &Response{Code: code, Msg: msg, Data: data}
}

func NewSuccessResponse(data any) *Response {
	return NewResponse(CodeOk, ``, data)
}

func NewFailResponse(code ResponseCode, err error) *Response {
	return NewResponse(code, err.Error(), nil)
}

func ReturnFail(ctx *gin.Context, code ResponseCode, err error) {
	ctx.JSON(http.StatusOK, NewFailResponse(code, err))
}

func ReturnSuccess(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, NewSuccessResponse(data))
}

// type Argument interface {
// 	Validate() error
// }

func BindJSON(ctx *gin.Context, data Argument) bool {
	var (
		err error
	)

	if err = ctx.ShouldBindJSON(data); err != nil {
		ctx.JSON(http.StatusOK, NewFailResponse(CodeBindArgumentErr, err))
		return true
	}

	if err = data.Validate(); err != nil {
		ctx.JSON(http.StatusOK, NewFailResponse(CodeValidateErr, err))
		return true
	}

	return false
}

type BatchAny[T comparable, V any] struct {
	Value V `json:"value"`
	BatchArgument[T]
}

//revive:disable:confusing-naming

func (b BatchAny[T, V]) Validate() error {
	if err := b.BatchArgument.Validate(); err != nil {
		return err
	}

	return nil
}

type BatchBoolArgument[T comparable] struct {
	BatchArgument[T]
	Value bool `json:"value"`
}

//revive:enable:confusing-naming

type BatchArgument[T comparable] struct {
	Data []T `json:"data"`
}

//revive:disable:confusing-naming

func (b BatchArgument[T]) Validate() error {
	if len(b.Data) == 0 {
		return errors.New(`数据不能为空`)
	}

	return nil
}

//revive:enable:confusing-naming

type SingleArgument[T string | ~int64] struct {
	Data T
}

//revive:disable:confusing-naming

func (s SingleArgument[T]) Validate() error {
	switch t := any(s.Data).(type) {
	case string:
		if t == `` {
			return errors.New(`不能为空`)
		}
	case int64:
		if t == 0 {
			return errors.New(`不能为空`)
		}
	default:
		v := reflect.ValueOf(s.Data)

		if v.CanInt() && v.Int() == 0 {
			return errors.New(`不能为空`)
		}

		return nil
	}

	return nil
}

//revive:enable:confusing-naming

type Query interface {
	Argument
	Scope() (gormHelpers.Scope, error)
}

type RealQuery interface {
	Query
	RealQuery(ctx context.Context) FinalQuery
}

type FinalQuery interface {
	Query
	Err() error
}

// HTTPListArgument 表格查询参数
type HTTPListArgument struct {
	Query       Query  `json:"query"`
	Sorts       Sorts  `json:"sorts"`
	DefaultSort string `json:"-"`
	PageNo      int    `json:"pageNo"`
	PageSize    int    `json:"pageSize"`
}

func (a *HTTPListArgument) UnmarshalBinary(data []byte) error {
	return msgpack.Unmarshal(data, a)
}

func (a HTTPListArgument) MarshalBinary() (data []byte, err error) {
	return msgpack.Marshal(a)
}

func (a HTTPListArgument) Scope() func(db *gorm.DB) *gorm.DB {
	return a.ScopeGeneric(ScopeSpec{
		Offset: true,
		Limit:  true,
		Order:  true,
		Query:  true,
	})
}

type ScopeSpec struct {
	Offset, Limit, Order, Query bool
}

func (a HTTPListArgument) scopeLimit(spec ScopeSpec, db *gorm.DB) *gorm.DB {
	if spec.Limit {
		if a.PageSize <= 0 {
			db = db.Limit(math.MaxInt32)
		} else {
			db = db.Limit(a.PageSize)
		}
	}

	return db
}

func (a HTTPListArgument) scopeOrder(spec ScopeSpec, db *gorm.DB) *gorm.DB {
	if spec.Order {
		orderStr := a.Sorts.Order()

		if orderStr != "" {
			db = db.Order(orderStr)
		} else if a.DefaultSort != "" {
			db = db.Order(a.DefaultSort)
		}
	}

	return db
}

func (a HTTPListArgument) scopeQuery(spec ScopeSpec, db *gorm.DB) *gorm.DB {
	if spec.Query {
		if a.Query != nil {
			query, _ := a.Query.Scope()
			db = db.Scopes(query)
		}
	}

	return db
}

func (a HTTPListArgument) scopeOffset(spec ScopeSpec, db *gorm.DB) *gorm.DB {
	if spec.Offset {
		db = db.Offset((a.PageNo - 1) * a.PageSize)
	}

	return db
}

func (a HTTPListArgument) ScopeGeneric(spec ScopeSpec) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		db = a.scopeOffset(spec, db)

		db = a.scopeLimit(spec, db)

		db = a.scopeOrder(spec, db)

		db = a.scopeQuery(spec, db)

		return db
	}
}

func (a HTTPListArgument) Validate() error {
	if a.PageNo < 0 {
		return fmt.Errorf(`开始页码[%d]必须大于等于0`, a.PageNo)
	}

	if a.PageSize < 0 {
		return fmt.Errorf(`数量上限[%d]必须大于0`, a.PageSize)
	}

	if a.Query != nil {
		if argument, ok := a.Query.(Argument); ok {
			if err := argument.Validate(); err != nil {
				return errors.Wrap(err, `查询条件校验失败`)
			}
		}
	}

	return nil
}

func (a HTTPListArgument) OffSetAndLimit(db *gorm.DB) *gorm.DB {
	db = db.Offset((a.PageNo - 1) * a.PageSize)

	if a.PageSize <= 0 {
		db = db.Limit(math.MaxInt32)
	} else {
		db = db.Limit(a.PageSize)
	}

	return db
}

func NewHTTPListArgument(query Query) (argument *HTTPListArgument, err error) {
	if err = IsPointer(query, false); err != nil {
		return nil, errors.Wrap(err, `query不满足要求`)
	}

	return &HTTPListArgument{Query: query, DefaultSort: `code desc`}, nil
}

/*
IsPointer 判断是否为指针
参数:
*	data    	interface{}	数据
*	allowNil	bool       	是否允许为空指针
返回值:
*	error   	error      	错误
*/
func IsPointer(data interface{}, allowNil bool) error {
	if data == nil {
		return errors.New(`data不能为nil`)
	}

	if kind := reflect.TypeOf(data).Kind(); kind != reflect.Ptr {
		return fmt.Errorf(`参数类型不是指针，而是[%s]`, kind.String())
	}

	if !allowNil {
		if reflect.ValueOf(data).IsNil() {
			return errors.New(`data 不能是nil指针`)
		}
	}

	return nil
}

type Sorts string

func (s Sorts) Order() string {
	split := strings.Split(string(s), ",")
	to := make([]string, len(split))

	for i := range split {
		to[i] = strings.Trim(split[i], ``)
		to[i] = strings.TrimSpace(to[i])

		if len(to[i]) > 1 {
			if to[i][:1] == "-" {
				to[i] = to[i][1:] + " desc"
			} else {
				to[i] += " asc"
			}
		}
	}

	return strings.Join(to, ",")
}

type ListResult struct {
	List    any   `json:"list"`
	Summary any   `json:"summary"`
	Total   int64 `json:"total"`
}

func NewListResult(total int64, list any) *ListResult {
	return &ListResult{Total: total, List: list}
}

func NewListResultWithSummary(total int64, list any, summary any) *ListResult {
	return &ListResult{Total: total, List: list, Summary: summary}
}

func ReturnList(ctx *gin.Context, count int64, data any) {
	ctx.JSON(http.StatusOK, NewSuccessResponse(NewListResult(count, data)))
}

// func CheckFromTo(dbTimeField string, from int64, to int64) []helpers.Scope {
// 	var scopes []helpers.Scope
//
// 	switch {
// 	case from == 0 && to == 0:
// 		now := helpers.NowInBeiJin()
// 		from = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, helpers.GetBeiJin()).Unix()
//
// 		fallthrough
// 	case from != 0 && to == 0:
// 		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
// 			return db.Where(dbTimeField+" >= ?", from)
// 		})
// 	case from == 0 && to != 0:
// 		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
// 			return db.Where(dbTimeField+" <= ?", to)
// 		})
// 	default:
// 		scopes = append(scopes, func(db *gorm.DB) *gorm.DB {
// 			return db.Where(dbTimeField+" BETWEEN ? AND ?", from, to)
// 		})
// 	}
//
// 	return scopes
// }

func HTTPListWithRealQuery(c *gin.Context, query FinalQuery) (returned bool, filter func(db *gorm.DB) *gorm.DB) {
	var (
		argument *HTTPListArgument
		err      error
	)

	if argument, err = NewHTTPListArgument(query); err != nil {
		ReturnFail(c, CodeServerErr, errors.Wrap(err, `构建请求`))
		return true, nil
	}

	if BindJSON(c, argument) {
		return true, nil
	}

	filter = argument.Scope()

	if query.Err() != nil {
		ReturnFail(c, CodeServerErr, query.Err())
		return true, nil
	}

	return false, filter
}

func GetDomain(req *http.Request) string {
	values, _ := url.Parse(req.Referer())

	if values != nil {
		return values.Host
	}

	return ``
}
