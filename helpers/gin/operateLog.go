package gin

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

var allRouter []*Handler

func GetAllRouter() []*Handler {
	return allRouter
}

func addRouter(handler *Handler) {
	allRouter = append(allRouter, handler)
}

type OperateLogHandler interface {
	Finish(err error, content string, toOperateUserID int64)
}

type GroupHandler interface {
	GetName() string
	gin.IRouter
	Derive(path string) GroupHandler
}

type GroupRouter struct {
	*gin.RouterGroup
	Name string
}

func NewGroupHandler(name string, iRouter *gin.RouterGroup) GroupHandler {
	return &GroupRouter{Name: name, RouterGroup: iRouter}
}

func (g *GroupRouter) GetName() string {
	return g.Name
}

func (g *GroupRouter) Derive(path string) GroupHandler {
	return &GroupRouter{
		Name:        g.Name,
		RouterGroup: g.RouterGroup.Group(path),
	}
}

// Handler 处理句柄，对gin.HandlerFunc进行封装
type Handler struct {
	path        string
	method      string
	msg         string
	groupName   string
	handlerFunc []gin.HandlerFunc
}

func (h *Handler) GroupName() string {
	return h.groupName
}

func (h *Handler) Path() string {
	return h.path
}

func (h *Handler) Method() string {
	return h.method
}

func (h *Handler) Msg() string {
	return h.msg
}

/*
NewHandler 新建处理句柄
参数:
*	path       	string            	路径
*	menu       	consts.OperateMenu	操作菜单
*	code       	consts.OperateCode	操作代码
*	method     	string            	HTTP方法
*	msg        	string            	功能描述
*	handlerFunc	gin.HandlerFunc   	GIN处理句柄
返回值:
*	*Handler   	*Handler          	句柄
*/
func NewHandler(path string, method, msg string, handlerFunc ...gin.HandlerFunc) *Handler {
	return &Handler{
		path:        path,
		method:      method,
		handlerFunc: handlerFunc,
		msg:         msg,
	}
}

// OperateLogRoutes 操作日志处理器
type OperateLogRoutes struct {
	*gin.RouterGroup
}

/*
NewOperateLogRoutes 新增操作日志处理器
参数:
*	routerGroup      	*gin.RouterGroup 	ginRouterGroup
返回值:
*	*OperateLogRoutes	*OperateLogRoutes
*/
func NewOperateLogRoutes(routerGroup *gin.RouterGroup) *OperateLogRoutes {
	return &OperateLogRoutes{RouterGroup: routerGroup}
}

func (o *OperateLogRoutes) Bind(handler *Handler) {
	switch handler.method {
	case http.MethodGet:
		o.RouterGroup.GET(handler.path, handler.handlerFunc...)
	case http.MethodPatch:
		o.RouterGroup.PATCH(handler.path, handler.handlerFunc...)
	case http.MethodPost:
		o.RouterGroup.POST(handler.path, handler.handlerFunc...)
	case http.MethodPut:
		o.RouterGroup.PUT(handler.path, handler.handlerFunc...)
	case http.MethodDelete:
		o.RouterGroup.DELETE(handler.path, handler.handlerFunc...)
	}
}

func HTTP(routerGroup GroupHandler, handlers ...*Handler) {
	for _, handler := range handlers {
		handler.groupName = routerGroup.GetName()

		bindHandler(routerGroup, handler)
	}
}

func bindHandler(routerGroup GroupHandler, handler *Handler) {
	switch handler.method {
	case http.MethodGet:
		routerGroup.GET(handler.path, handler.handlerFunc...)
	case http.MethodPatch:
		routerGroup.PATCH(handler.path, handler.handlerFunc...)
	case http.MethodPost:
		routerGroup.POST(handler.path, handler.handlerFunc...)
	case http.MethodPut:
		routerGroup.PUT(handler.path, handler.handlerFunc...)
	case http.MethodDelete:
		routerGroup.DELETE(handler.path, handler.handlerFunc...)
	}

	handler.path = routerGroup.(*GroupRouter).BasePath() + handler.path

	// 留着权限初始化使用
	addRouter(handler)
}
