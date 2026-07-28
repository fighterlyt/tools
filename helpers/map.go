package helpers

import "context"

// AffiliateMap 关联的map，用于有时候key->input + key->output
type AffiliateMap[T, V any, K comparable] map[K]struct {
	Input  T // 输入
	Output V // 输出
}

/*
NewAffiliateMap 新建关联map
模板参数:
* T         any                                 任意类型，输入,用于遍历
* V         any                                 任意类型，输出，和T一一对应
* K         comparable                          Key,和T一一对应
参数:
*	ctx     	context.Context                    	上下文
*	slices  	[]T                                	输入
*	getKey  	func(T) K                          	获取key
*	getValue	func(context.Context, T) (V, error) 获取值
返回值:
*	result  	AffiliateMap[T, V, K]              	结果
*	err     	error                              	错误
*/
func NewAffiliateMap[T, V any, K comparable](ctx context.Context, slices []T, getKey func(T) K, getValue func(context.Context, T) (V, error)) (result AffiliateMap[T, V, K], err error) {
	var (
		value V
	)

	result = make(map[K]struct {
		Input  T
		Output V
	}, len(slices))

	for i := range slices {
		key := getKey(slices[i])

		if value, err = getValue(ctx, slices[i]); err != nil {
			return nil, err
		}

		result[key] = struct {
			Input  T
			Output V
		}{Input: slices[i], Output: value}
	}

	return result, nil
}

func GetAllMapValue[T comparable, V any](data map[T]V) []V {
	result := make([]V, 0, len(data))

	for k := range data {
		result = append(result, data[k])
	}

	return result
}

func EnsureMap[T comparable, V any](data map[T]V) map[T]V {
	if data == nil {
		return map[T]V{}
	}

	return data
}

func CombineMap[K comparable, V any](base, data map[K]V) map[K]V {
	base = EnsureMap(base)

	for k := range data {
		base[k] = data[k]
	}

	return base
}

func EnsureMapElement[K comparable, V any](data map[K]*V, key K) map[K]*V {
	data = EnsureMap(data)

	if _, exist := data[key]; !exist {
		data[key] = new(V)
	}

	return data
}

func RevertMap[K, V comparable](data map[K]V) map[V]K {
	result := make(map[V]K, len(data))

	for k := range data {
		result[data[k]] = k
	}

	return result
}
