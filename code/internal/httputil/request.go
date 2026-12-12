package httputil

import (
	"github.com/gin-gonic/gin"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/fres"
)

func ShortBindError(err error) string {
	return "参数错误：" + err.Error()
}

func SimpleBindError(error) string {
	return "参数错误"
}

func BindAndValidate[T any](c *gin.Context, bindError ...func(error) string) (*T, bool) {
	var req T
	if err := c.ShouldBind(&req); err != nil {
		message := "参数错误,错误信息：" + err.Error()
		if len(bindError) > 0 && bindError[0] != nil {
			message = bindError[0](err)
		}
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: message})
		return nil, false
	}
	if err := fit.Validate(req); err != nil {
		fres.ErrJson(c, fres.ResponseErr{Code: fres.StatusClientErr, ErrMsg: err.Error()})
		return nil, false
	}
	return &req, true
}
