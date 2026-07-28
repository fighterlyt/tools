package helpers

import (
	"github.com/gin-gonic/gin"
	"github.com/pkg/errors"
)

func CtxError(ctx *gin.Context, err error) {
	_ = ctx.Error(errors.Wrapf(err, "url:%s", ctx.Request.URL.String()))
}
