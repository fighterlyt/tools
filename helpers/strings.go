package helpers

import (
	"strings"
)

/*
ContainsSub 是否包含任意一个子集
参数:
*	data      	string   	全集
*	candidates	...string	子集
返回值:
*	bool      	bool     	是否包含
*/
func ContainsSub(data string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(candidate, data) {
			return true
		}
	}

	return false
}

/*
ContainsSubReverse 是否包含任意一个子集 和ContainsSub 相关
参数:
*	data      	string   	全集
*	candidates	...string	子集
返回值:
*	bool      	bool     	是否包含
*/
func ContainsSubReverse(data string, candidates ...string) bool {
	for _, candidate := range candidates {
		if strings.Contains(data, candidate) {
			return true
		}
	}

	return false
}

/*
Contains 是否保存，判断数组中是否存在某个字符串
参数:
*	value     	string   	是否存在的值
*	candidates	...string	数组
返回值:
*	bool      	bool     	返回值1
*/
func Contains(value string, candidates ...string) bool {
	for _, candidate := range candidates {
		if value == candidate {
			return true
		}
	}

	return false
}

/*
IsStringEmpty 判断字符串是否为空
参数:
*	str 	string	参数1
返回值:
*	bool	bool  	返回值1
*/
func IsStringEmpty(str string) bool {
	return strings.TrimSpace(str) == ``
}

/*HideString 隐藏字符串，只留下前N后N,中间部分*
参数:
*	limit 	int   	保留不变的长度,前limit和后limit 不变
*	data  	string	数据
* replace string  替换的字符串,单个
返回值:
*	string	string	返回值1
*/

func HideString(limit int, data, replace string) string {
	if len(data) <= limit*2 {
		return data
	}

	return data[:limit] + strings.Repeat(replace, len(data)-limit*2) + data[len(data)-limit:]
}

/*
HideSpecificLength 替换中间的n位,长度至少大2个(保证一前一后)，那么会不做替换
参数:
*	data   	string	原数据
*	replace	string	被替换的字符串(不是单个字符)
返回值:
*	string 	string	结果
*/
func HideSpecificLength(data, replace string) string {
	return HideSpecificLengthWithLength(data, replace, len(replace))
}

func HideSpecificLengthWithLength(data, replace string, length int) string {
	if len(data) < length+two || length <= 0 || len(replace) == 0 {
		return data
	}

	var (
		start int
	)

	if (length+len(data))%two == 0 { // 都是奇数或者都是偶数，绝对的中间是有的
		start = len(data)/two - length/two
	} else { // 有奇有偶，需要去对
		start = (len(data) - length - 1) / two
	}

	return data[:start] + replace + data[start+length:]
}

const (
	two = 2
)

func Split[T ~string](data, delimiter string) []T {
	stringFields := strings.Split(data, delimiter)

	result := make([]T, 0, len(stringFields))

	for i := range stringFields {
		result = append(result, T(stringFields[i]))
	}

	return result
}
