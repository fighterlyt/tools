package gin

import "github.com/gin-gonic/gin"

/*
Param 类似于gin.Context.Param(key string)string 方法，只是将类型转换包含其他
参数:
*	c      	*gin.Context                	gin的上下文
*	key    	string                      	key
*	convert	func(data string) (T, error)	转换方法，不能为空
返回值:
*	T      	T                           	期望类型
*	error  	error                       	错误
*/
func Param[T any](c *gin.Context, key string, convert func(data string) (T, error)) (T, error) {
	var (
		stringData = c.Param(key)
	)

	return convert(stringData)
}
