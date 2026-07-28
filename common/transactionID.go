package common

import (
	"context"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

type transactionType int

var (
	transactionKey = transactionType(0)
)

/*
SetGINTransactionID 设置事务ID
参数:
*	c	*gin.Context	参数1
返回值:
*/
func SetGINTransactionID(c *gin.Context) {
	id := primitive.NewObjectID().Hex()

	ctx := c.Request.Context()

	c.Request = c.Request.WithContext(context.WithValue(ctx, transactionKey, id))
}

/*
SetTransactionID 设置事务ID
参数:
*	ctx	context.Context 上下文
* id  string          id,如果为空，会自动生成一个
返回值:
*/
func SetTransactionID(ctx context.Context, id string) context.Context {
	if id == `` {
		id = primitive.NewObjectID().Hex()
	}

	return context.WithValue(ctx, transactionKey, id)
}

/*
GetTransactionID 获取事务ID
参数:
*	ctx          	context.Context	参数1
返回值:
*	transactionID	string         	返回值1
*/
func GetTransactionID(ctx context.Context) (transactionID string) {
	value := ctx.Value(transactionKey)

	if value == nil {
		return ``
	}

	if stringValue, ok := value.(string); ok {
		return stringValue
	}

	return ``
}
