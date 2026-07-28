package helpers

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"reflect"
	"runtime/debug"
	"sort"
	"strings"
	"sync"

	"github.com/pkg/errors"
	"go.uber.org/multierr"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	JSONType = `JSON`
)

func ScanFromGorm(data any, value any) error {
	switch d := data.(type) {
	case []byte:
		return json.Unmarshal(d, value)
	default:
		return fmt.Errorf(`不支持的类型[%s]`, reflect.TypeOf(data).String())
	}
}

func ForRange[T any, V any](slice []T, op func(T, V) V) V {
	var (
		v V
	)

	for _, item := range slice {
		v = op(item, v)
	}

	return v
}
func RemoveDuplicate[T comparable](slice []T) []T {
	dict := make(map[T]struct{}, len(slice))

	for _, item := range slice {
		dict[item] = struct{}{}
	}

	result := make([]T, 0, len(dict))

	for key := range dict {
		result = append(result, key)
	}

	return result
}

/*
RemoveDuplicateGeneric 基于字段去重
参数:
*	slice	[]T      	任务slice
*	get  	func(T) V	从每个元素中找到自己的key
返回值:
*	[]T  	[]T      	去重后的数据
*/
func RemoveDuplicateGeneric[T any, V comparable](slice []T, get func(T) V) []T {
	var (
		dict   = make(map[V]struct{}, len(slice))
		result = make([]T, 0, len(dict))
	)

	for i, item := range slice {
		if _, exist := dict[get(item)]; !exist {
			dict[get(item)] = struct{}{}

			result = append(result, slice[i])
		}
	}

	return result
}

/*
Count 数组计数，有可选的过滤器filter,如果过滤器存在，那么只有返回true,否则全部都算
参数:
*	slice 	[]T         	需要计数的数组
*	filter	func(T) bool	过滤，可以为空
返回值:
*	int   	int         	返回值1
*/
func Count[T any](slice []T, filter func(T) bool) int {
	var (
		count int
	)

	for i := 0; i < len(slice); i++ {
		if filter == nil || filter(slice[i]) {
			count++
		}
	}

	return count
}

/*
Remove 数组移出元素，符合条件的元素将被移出，注意输入的slice 会被修改
参数:
*	slice 	[]T         	操作的数组
*	remove	func(T) bool	过滤条件
返回值:
*	[]T   	[]T         	移出后的结果
*/
func Remove[T any](slice []T, remove func(T) bool) []T {
	for i := 0; i < len(slice); i++ {
		if !remove(slice[i]) {
			continue
		}

		if i != len(slice)-1 {
			copy(slice[i:], slice[i+1:])
		}

		slice = slice[:len(slice)-1]
		i--
	}

	return slice
}

/*
Filter 数组过滤元素，符合条件的元素将被输出，
参数:
*	slice 	[]T         	操作的数组
*	filter	func(T) bool	过滤条件
返回值:
*	[]T   	[]T         	结果
*/
func Filter[T any](slice []T, filter func(T) bool) []T {
	var (
		result = make([]T, 0, len(slice))
	)

	for i := range slice {
		if filter(slice[i]) {
			result = append(result, slice[i])
		}
	}

	return result
}

/*
First 类似于Filter,不过只返回符合条件的第一个和是否获取到
参数:
*	slice 	[]T         	操作的数组
*	filter	func(T) bool	过滤条件
返回值:
*	result  T         	  符合条件的第一个
* found   bool          是否有符合的
*/
func First[T any](slice []T, filter func(T) bool) (result T, found bool) {
	for i := range slice {
		if filter(slice[i]) {
			return slice[i], true
		}
	}

	return result, false
}

/*
Take  Filter+Remove 同时返回符合条件的和不符合条件的
参数:
*	slice 	[]T         	操作数据
*	filter	func(T) bool	过滤器
返回值:
*	taken 	[]T         	符合条件的
*	left  	[]T         	不符合条件的
*/
func Take[T any](slice []T, filter func(T) bool) (taken []T, left []T) {
	taken = make([]T, 0, len(slice))
	left = make([]T, 0, len(slice))

	for i := 0; i < len(slice); i++ {
		if filter(slice[i]) {
			taken = append(taken, slice[i])
		} else {
			left = append(left, slice[i])
		}
	}

	return taken, left
}

/*
Extract 提取数据
参数:
*	slice  	[]T      	原始数组
*	extract	func(T) V	提取方法
返回值:
*	[]V    	[]V      	提取后的数组
*/
func Extract[T, V any](slice []T, extract func(T) V) []V {
	var (
		result = make([]V, 0, len(slice))
	)

	for i := range slice {
		result = append(result, extract(slice[i]))
	}

	return result
}

func Extracts[T, V any](slice []T, extract func(T) []V) []V {
	var (
		result = make([]V, 0, len(slice))
	)

	for i := range slice {
		result = append(result, extract(slice[i])...)
	}

	return result
}
func Extract2Level[T, V, J any](slice []T, extract func(T) []V, match func(V) bool, get func(T) J) (got bool, value J) {
	for i := range slice {
		items := extract(slice[i])

		for j := range items {
			if match(items[j]) {
				return true, get(slice[i])
			}
		}
	}

	return false, value
}

func Last[T any](slice []T) (result T) {
	if len(slice) == 0 {
		return result
	}

	return slice[len(slice)-1]
}

type Slice[T any] []T

func NewSliceFromMap[T comparable, V any](data map[T]V) (key []T, value []V) {
	key = make([]T, 0, len(data))

	value = make([]V, 0, len(data))

	for k := range data {
		key = append(key, k)
		value = append(value, data[k])
	}

	return key, value
}

func NewSlice[T any](capacity int) *Slice[T] {
	var (
		data Slice[T] = make([]T, 0, capacity)
	)

	return &data
}

func (s Slice[T]) GormDataType() string {
	return JSONType
}

func (s Slice[T]) Value() (driver.Value, error) {
	if len(s) == 0 {
		return json.Marshal([]T{})
	}

	return json.Marshal(s)
}

func (s *Slice[T]) Scan(data any) error {
	return ScanFromGorm(data, s)
}

func (s *Slice[T]) Slice() []T {
	if s == nil {
		return nil
	}

	return *s
}

func (s *Slice[T]) Append(item T) {
	*s = append(*s, item)
}

func (s *Slice[T]) Len() int {
	return len(*s)
}
func (s Slice[T]) GormValue(_ context.Context, db *gorm.DB) clause.Expr {
	var (
		data []byte
	)

	if len(s) == 0 {
		data, _ = json.Marshal([]string{}) //nolint:errchkjson  //没有对应的返回值
	} else {
		data, _ = json.Marshal(s) //nolint:errchkjson  //没有对应的返回值
	}

	if db.Dialector.Name() == `mysql` {
		if v, ok := db.Dialector.(*mysql.Dialector); ok && !strings.Contains(v.ServerVersion, "MariaDB") && string(data) != `[]` {
			return gorm.Expr("CAST(? AS JSON)", string(data))
		}
	}

	return gorm.Expr("?", string(data))
}
func (s Slice[T]) All(filter func(T) bool) bool {
	for _, elem := range s {
		if !filter(elem) {
			return false
		}
	}

	return true
}

func (s Slice[T]) ForRange(ctx context.Context, concurrent bool, op func(context.Context, T) error, immediate bool) error {
	if !concurrent {
		return s.ForRangeNotConcurrent(ctx, op, immediate)
	}

	return s.ForRangeConcurrent(ctx, op)
}

func (s Slice[T]) ForRangeConcurrent(ctx context.Context, op func(context.Context, T) error) error {
	var (
		err error
		wg  = &sync.WaitGroup{}
		ch  = make(chan error, len(s))
	)

	wg.Add(len(s))

	for i := range s {
		go func(value T) {
			defer wg.Done()

			defer func() {
				if x := recover(); x != nil {
					ch <- fmt.Errorf(`panic [%s]`, string(debug.Stack()))
				}
			}()

			ch <- op(ctx, value)
		}(s[i])
	}

	wg.Wait()

	close(ch)

	for single := range ch {
		if single != nil {
			err = multierr.Append(err, single)
		}
	}

	return err
}

func (s Slice[T]) ForRangeNotConcurrent(ctx context.Context, op func(context.Context, T) error, immediate bool) error {
	var (
		singleErr, err error
	)

	for i := range s {
		if singleErr = op(ctx, s[i]); singleErr != nil {
			if immediate {
				return singleErr
			}

			err = multierr.Append(err, singleErr)
		}
	}

	return err
}

func In[T any](slice []T, data T, equal func(one, another T) bool) bool {
	for _, item := range slice {
		if equal(item, data) {
			return true
		}
	}

	return false
}

func EqualIn[T comparable](one, another T) bool {
	return one == another
}

/*
EqualSlice 忽略顺序 比较数组，注意，如果有重复元素，每个都算，
参数:
*	one    	[]T 	参数1
*	another	[]T 	参数2
返回值:
*	bool   	bool	返回值1
*/
func EqualSlice[T comparable](one, another []T) bool {
	if len(one) != len(another) {
		return false
	}

	var (
		result        = make(map[T]int, len(one))
		anotherResult = make(map[T]int, len(another))
	)

	for i := range one {
		result[one[i]]++
	}

	for i := range another {
		anotherResult[another[i]]++
	}

	for k, v := range result {
		if anotherResult[k] != v {
			return false
		}

		delete(anotherResult, k)
	}

	return len(anotherResult) == 0
}

func IndexWithDefault[T comparable](slice []T, index int, defaultValue T) T {
	if len(slice) > index {
		return slice[index]
	}

	return defaultValue
}

func IndexWithOut[T comparable](slice []T, index int) (t T, err error) {
	if len(slice) > index {
		return slice[index], nil
	}

	return t, fmt.Errorf(`下标越界[%d]`, index)
}

// MYSQLSlice 实现了Gorm 自动的数组实现
type MYSQLSlice interface {
	// UpdateSet  mysql更新,用参数替换数据库当前值
	UpdateSet(pre, field string) map[string]any
	// UpdateAdd mysql 更新,参数添加到数据库当前值
	UpdateAdd(pre, field string) map[string]any
	// UpdateReset mysql 删除,清空数据库当前值
	UpdateReset(pre, field string) map[string]any
	// UpdateRemove  mysql 删除，从数据库当前值中移除参数
	UpdateRemove(pre, field string) map[string]any
	// QueryHasAny 查询，只要有其中任意一个就ok了
	QueryHasAny(ctx context.Context, pre, field string) (context.Context, func(db *gorm.DB) *gorm.DB)
	// QueryHasAll 查询，必须具备其中全部值
	QueryHasAll(ctx context.Context, pre, field string) (context.Context, func(db *gorm.DB) *gorm.DB)
	// QueryNotHaveAny 查询，必须没有其中任意一个值
	QueryNotHaveAny(ctx context.Context, pre, field string) (context.Context, func(db *gorm.DB) *gorm.DB)
	// GetQueryError 获取查询构建错误
	GetQueryError(ctx context.Context) error
}

func (s Slice[T]) UpdateSet(pre, field string) map[string]any {
	return map[string]any{
		s.field(pre, field): s,
	}
}

func (s Slice[T]) field(pre, field string) string {
	if pre == "" {
		return field
	}

	return strings.Join([]string{pre, field}, `.`)
}

func (s Slice[T]) UpdateAdd(pre, field string, total bool) map[string]any {
	var (
		value interface{} = s
	)

	if len(s) == 0 {
		return map[string]any{}
	}

	if !total {
		value = s[0]
	}

	return map[string]any{
		s.field(pre, field): gorm.Expr("JSON_ARRAY_APPEND(?, '$', ?)", gorm.Expr(s.field(pre, field)), value),
	}
}

func (s Slice[T]) UpdateReset(pre, field string) map[string]any {
	return map[string]any{
		s.field(pre, field): nil,
	}
}

func (s Slice[T]) UpdateRemove(pre, field string) map[string]any {
	column := s.field(pre, field)

	// 构建多个 JSON_REMOVE 表达式
	removeExprParts := []string{}

	for _, v := range s {
		valueStr := fmt.Sprintf("%v", v) // 将泛型值转换为字符串
		removeExprParts = append(removeExprParts, `JSON_UNQUOTE(JSON_SEARCH(`+column+`, 'one', '`+valueStr+`'))`)
	}

	// 拼接 JSON_REMOVE 表达式
	removeExpr := strings.Join(removeExprParts, ", ")
	if removeExpr == "" {
		// 如果没有值，直接返回不做修改
		return map[string]any{
			column: gorm.Expr(column),
		}
	}

	// 返回更新 SQL 表达式
	return map[string]any{
		column: gorm.Expr(`
            CASE 
                WHEN JSON_SEARCH(?, 'one', ?) IS NOT NULL 
                THEN JSON_REMOVE(?, `+removeExpr+`) 
                ELSE ? 
            END
        `, gorm.Expr(column), fmt.Sprintf("%v", s[0]), gorm.Expr(column), gorm.Expr(column)),
	}
}

func (s Slice[T]) QueryHasAny(ctx context.Context, pre, field string) (context.Context, func(db *gorm.DB) *gorm.DB) {
	ctx, conditions := s.joinQueryElement(ctx, `JSON_CONTAINS`, pre, field)

	scope := func(db *gorm.DB) *gorm.DB {
		// 使用 OR 将所有条件连接起来
		return db.Where(strings.Join(conditions, " OR "))
	}

	return ctx, scope
}

func (s Slice[T]) QueryHasAll(ctx context.Context, pre, field string) (context.Context, func(db *gorm.DB) *gorm.DB) {
	ctx, conditions := s.joinQueryElement(ctx, `JSON_CONTAINS`, pre, field)

	scope := func(db *gorm.DB) *gorm.DB {
		// 使用 AND 将所有条件连接起来
		return db.Where(strings.Join(conditions, " AND "))
	}

	return ctx, scope
}

func (s Slice[T]) QueryNotHaveAny(ctx context.Context, pre, field string) (context.Context, func(db *gorm.DB) *gorm.DB) {
	ctx, conditions := s.joinQueryElement(ctx, `NOT JSON_CONTAINS`, pre, field)

	scope := func(db *gorm.DB) *gorm.DB {
		// 使用 NOT 将所有条件连接起来
		return db.Where(strings.Join(conditions, " AND "))
	}

	return ctx, scope
}

// 错误存储的 key
type ctxKey string

const queryErrorKey ctxKey = "gormSliceError"

// GetQueryError 获取查询构建错误
func GetQueryError(ctx context.Context) error {
	if err, ok := ctx.Value(queryErrorKey).(error); ok {
		return err
	}

	return nil
}

func (s Slice[T]) joinQueryElement(ctx context.Context, fName, pre, field string) (context.Context, []string) {
	var (
		conditions = make([]string, 0)
		err        error
	)

	for _, v := range s {
		// 使用 json.Marshal 来序列化值，确保格式正确
		valueBytes, singleErr := json.Marshal(v)
		if singleErr != nil {
			err = multierr.Append(err, errors.Wrapf(singleErr, `处理[%v]`, v))

			continue
		}

		condition := fmt.Sprintf("%s(%s, '%v')", fName, s.field(pre, field), string(valueBytes))

		conditions = append(conditions, condition)
	}

	// 将错误嵌入到 ctx 中
	ctx = context.WithValue(ctx, queryErrorKey, err)

	return ctx, conditions
}

// CappedSlice 限定了数量上限的Slice,每次Append如果容量已经满，会移除第一个
type CappedSlice[T any] struct {
	lock     *sync.RWMutex // 并发锁
	data     []T           // 内部操作的数据
	output   []T           // 对外输出的数据
	capacity int           // 容量
	end      int           // 下一个元素的写入位置
}

func NewCappedSlice[T any](capacity int) *CappedSlice[T] {
	return &CappedSlice[T]{
		data:     make([]T, capacity),
		output:   make([]T, capacity),
		capacity: capacity,
		lock:     &sync.RWMutex{},
	}
}

func (n *CappedSlice[T]) Append(data T) {
	n.lock.Lock()

	defer n.lock.Unlock()

	n.appendWithoutLock(data)

	copy(n.output, n.data[:n.end])
}

func (n *CappedSlice[T]) appendWithoutLock(data T) {
	if n.end == n.capacity {
		for i := 1; i < n.capacity; i++ {
			n.data[i-1] = n.data[i]
		}

		n.end--
	}

	n.data[n.end] = data
	n.end++
}

func (n *CappedSlice[T]) AppendWithFill(data T, need func(previous, current T) ([]T, bool)) {
	n.lock.Lock()

	defer n.lock.Unlock()

	var (
		previous T
	)

	if n.end != 0 {
		previous = n.data[n.end-1]
	}

	filled, needFill := need(previous, data)

	if needFill {
		for _, item := range filled {
			n.appendWithoutLock(item)
		}
	}

	n.appendWithoutLock(data)

	copy(n.output, n.data[:n.end])
}

func (n CappedSlice[T]) Slice() []T {
	n.lock.RLock()
	defer n.lock.RUnlock()

	return n.output[:n.end]
}

/*
FillSlice 填充数组,遍历每一个元素数据，如果需要添加，返回的元素将添加在当前元素的下一个位置
参数:
*	slice	[]T               原始数据
*	need 	func(T) (T, bool)	是否需要添加,true表示需要，
返回值:
*	[]T  	[]T              	处理结果
*/
func FillSlice[T any](slice []T, need func(T) (T, bool)) []T {
	for i := 0; i < len(slice); i++ {
		result, need := need(slice[i])
		if need {
			slice = append(slice, result)

			for j := len(slice) - 1; j > i; j-- {
				slice[j] = slice[j-1]
			}

			slice[i+1] = result

			i++
		}
	}

	return slice
}

func Map2Slice[T comparable, V, K any](data map[T]V, newElement func(T, V) K) []K {
	var (
		result = make([]K, 0, len(data))
	)

	for k := range data {
		item := newElement(k, data[k])

		result = append(result, item)
	}

	return result
}

func SortSlice[T, V any](data []T, getField func(T) V, less func(V, V) bool) {
	sort.Slice(data, func(i, j int) bool {
		return less(getField(data[i]), getField(data[j]))
	})
}

/*
SortSliceBySlice 通过另一个slice 对slice 排序
参数:
*	data    	[]T      	待排序的数据
*	getField	func(T) V	获取用于排序的字段
*	orders  	[]V      	用于排序的字段数组(下标越靠前，最终顺序越靠前)
*	lack    	bool     	如果用于排序的字段不存在，靠前(true)靠后(false)
返回值:
*/
func SortSliceBySlice[T any, V comparable](data []T, getField func(T) V, orders []V, lack bool) {
	var (
		ordersMap        = make(map[V]int, len(orders))
		exist            bool
		ordersI, ordersJ int
	)

	for i := range orders {
		ordersMap[orders[i]] = i
	}

	sort.Slice(data, func(i, j int) bool {
		fieldI := getField(data[i])
		fieldJ := getField(data[j])

		ordersI, exist = ordersMap[fieldI]

		if !exist {
			return lack
		}

		ordersJ, exist = ordersMap[fieldJ]

		if !exist {
			return !lack
		}

		return ordersI < ordersJ
	})
}

/*
DealPathString 处理代理
参数：
original:原字符串
newItem：新增项
返回值：
组装完成后的字符串
*/
func DealPathString(original string, newItem string, length int) string {
	items := strings.Split(original, ",")

	if len(items) >= length {
		items = items[1:]
	}

	items = append(items, newItem)

	return strings.Join(items, ",")
}

type JSONArrayHandler struct {
}

func (JSONArrayHandler) field(pre, field string) string {
	if pre == "" {
		return field
	}

	return strings.Join([]string{pre, field}, `.`)
}

func (s JSONArrayHandler) UniqueAppend(pre, field string, data any) (filter func(*gorm.DB) *gorm.DB, updates map[string]any) {
	return func(db *gorm.DB) *gorm.DB {
			return db.Where(fmt.Sprintf(`JSON_CONTAINS(%s, ?)=0`, s.field(pre, field)), fmt.Sprintf(`"%v"`, data))
		}, map[string]any{
			s.field(pre, field): gorm.Expr("JSON_ARRAY_APPEND(?, '$', ?)", gorm.Expr(s.field(pre, field)), data),
		}
}

func (s JSONArrayHandler) UniqueRemove(pre, field string, data any) (filter func(*gorm.DB) *gorm.DB, updates map[string]any) {
	var (
		fieldName = s.field(pre, field)
	)

	return func(db *gorm.DB) *gorm.DB {
			return db.Where(fmt.Sprintf(`JSON_CONTAINS(%s, ?)!=0`, s.field(pre, field)), fmt.Sprintf(`"%v"`, data))
		}, map[string]any{
			fieldName: gorm.Expr(fmt.Sprintf("JSON_REMOVE(%s, JSON_UNQUOTE(JSON_SEARCH(%s, 'one', ?)))", fieldName, fieldName), data),
		}
}

/*
FillWithTransform 数组中填充空白
* 泛型参数
* T                 any                 数组元素的类型
* V                 comparable          用于排序的字段类型
* K                 any                 排序上下界的真实类型
参数:
*	slice   	        []T               	用于填充空白的数组
*	getOrder	        func(T) V         	从数组中每个元素获取对应排序
*	minOrder	        *K                	最小的排序值,注意，越界的部分不会被删除
*	maxOrder	        *K                	最大的排序值，注意，越界的部分不会被删除
* getOrderFromValue func(K)V            从真实类型得到排序类型
*	next    	        func(V) (V, error)	计算下一个排序值
*	compare 	        func(V, V) bool   	比较两个排序值的大小，如果第一个小于第二个,返回 true,否则返回 false
*	newT    	        func(V) T         	用排序值构建新内容
返回值:
*	result  	        []T               	填充后的数组
*	err     	        error             	错误
*/
func FillWithTransform[T any, V comparable, K any](slice []T, getIndex func(T) V, minOrder, maxOrder *K, next func(V) (V, error), compare func(V, V) bool, newT func(V) T, getOrderFromValue func(K) V) (result []T, err error) {

	var (
		realMinOrder *V
		realMaxOrder *V
	)

	if minOrder != nil {
		realMinOrderValue := getOrderFromValue(*minOrder)
		realMinOrder = &realMinOrderValue
	}

	if maxOrder != nil {
		realMaxOrderValue := getOrderFromValue(*maxOrder)
		realMaxOrder = &realMaxOrderValue
	}

	return Fill(slice, getIndex, realMinOrder, realMaxOrder, next, compare, newT)
}

/*
Fill 数组中填充空白
* 泛型参数
* T         any                 数组元素的类型
* V         comparable          用于排序的字段类型
参数:
*	slice   	[]T               	用于填充空白的数组
*	getOrder	func(T) V         	从数组中每个元素获取对应排序
*	minOrder	*V                	最小的排序值,注意，越界的部分不会被删除
*	maxOrder	*V                	最大的排序值，注意，越界的部分不会被删除
*	next    	func(V) (V, error)	计算下一个排序值
*	compare 	func(V, V) bool   	比较两个排序值的大小，如果第一个小于第二个,返回 true,否则返回 false
*	newT    	func(V) T         	用排序值构建新内容
返回值:
*	result  	[]T               	填充后的数组
*	err     	error             	错误
*/
func Fill[T any, V comparable](slice []T, getIndex func(T) V, minOrder, maxOrder *V, next func(V) (V, error), compare func(V, V) bool, newT func(V) T) (result []T, err error) {
	sort.Slice(slice, func(i, j int) bool {
		return compare(getIndex(slice[i]), getIndex(slice[j]))
	})

	if len(slice) == 0 {
		if minOrder == nil || maxOrder == nil {
			return nil, nil
		}

		slice = append(slice, newT(*minOrder))
		slice = append(slice, newT(*maxOrder))
	}

	// 先补充中间的空白
	if slice, err = fillBetween(slice, getIndex, next, compare, newT); err != nil {
		return nil, errors.Wrap(err, `填充中间`)
	}

	if slice, err = fillBefore(slice, getIndex, minOrder, next, compare, newT); err != nil {
		return nil, errors.Wrap(err, `补充开始部分`)
	}

	if slice, err = fillAfter(slice, getIndex, maxOrder, next, compare, newT); err != nil {
		return nil, errors.Wrap(err, `补充结束部分`)
	}

	return slice, nil
}
func fillBetween[T any, V comparable](slice []T, getIndex func(T) V, next func(V) (V, error), compare func(V, V) bool, newT func(V) T) (result []T, err error) {
	var (
		nextCalOrder V
	)

	for i := 0; i < len(slice)-1; i++ {
		currentOrder := getIndex(slice[i])
		nextOrder := getIndex(slice[i+1])

		if nextCalOrder, err = next(currentOrder); err != nil {
			return nil, errors.Wrapf(err, `计算下一个[%v]错误`, currentOrder)
		}

		if !compare(nextCalOrder, nextOrder) {
			continue
		}

		fill := newT(nextCalOrder)

		slice = append(slice, fill)

		copy(slice[i+2:], slice[i+1:])

		slice[i+1] = fill
	}

	return slice, nil
}

func fillBefore[T any, V comparable](slice []T, getIndex func(T) V, minOrder *V, next func(V) (V, error), compare func(V, V) bool, newT func(V) T) (result []T, err error) {
	var (
		firstOrder = getIndex(slice[0])
	)

	if minOrder == nil || !compare(*minOrder, firstOrder) {
		return slice, nil
	}

	minItem := newT(*minOrder)

	slice = append(slice, minItem)
	copy(slice[1:], slice[0:len(slice)-1])

	slice[0] = minItem

	return fillBetween(slice, getIndex, next, compare, newT)
}

func fillAfter[T any, V comparable](slice []T, getIndex func(T) V, maxOrder *V, next func(V) (V, error), compare func(V, V) bool, newT func(V) T) (result []T, err error) {
	var (
		firstOrder = getIndex(slice[len(slice)-1])
	)

	if maxOrder == nil || !compare(firstOrder, *maxOrder) {
		return slice, nil
	}

	minItem := newT(*maxOrder)

	slice = append(slice, minItem)

	return fillBetween(slice, getIndex, next, compare, newT)
}
