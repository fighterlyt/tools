[TOC]

# 版本

| 版本  | 修改时间             | 修改人 | 修改内容 |
|-----|------------------|-----|------|
| 0.1 | 2023-02-04 09:10 | 高山  | 初步完成 |

# 概述

将项目中的gin部分业务提取

# 详述

## 结构

* init.go 初始化相关
* context.go *gin.Context中存放的数据
* service.go 定义了服务需要实现的接口`Service`
* operateLog.go 操作日志相关
* helpers.go 一些简单封装的方便方法

## 逐个文件解析

### 初始化 init()

### 操作日志相关

应用有实现`内部操作日志`功能，简单而言，所有非`GET`的HTTP操作，都需要记录日志`OperateLog`

* `NewHandler()`创建`Handler`
* `OperateLogRoutes.Bind()`挂载`Handler`
    1. 会`Use(OperateLogRoutes.log)`,自动写入操作日志，相关的信息自`Handler`

```mermaid
sequenceDiagram
    participant gin as GIN
    participant routes as OperateLogRoutes
    participant func as 业务处理句柄
    participant log as 操作日志

title : 操作日志
autonumber ;

gin->>routes: Use
routes->>routes: 判断是否需要记录
alt 不需要
routes->>func: 调用
func->>routes: 返回
routes->>gin: 返回
else
routes->>routes: 生成操作日志处理句柄
note over routes: StartOperateLog()
routes-->>log: 数据
note over routes, log: 操作菜单、操作代码来自Handler<br>账号类型、账号级别来自上下文
routes->>func: 调用
func->>func: 写入操作详情
note over func: SetOPContent()/SetOPContentf()
func->>routes: 返回
routes-->>log: 补充日志数据
note over routes, log: 详情来自GetOPContent()<br>错误来自GIN

routes->>gin: 结束
end
```

#### 例子

充值订单审核拒绝

```go
func (s *srv) httpReject(c *gin.Context) {
var (
req = &account.RejectReq{
ID:      gconv.Int64(c.Param("id")),
Account: ginHelper.GetAccount(c),
}
err error
ctx = c.Request.Context()
)

if err = service.ShouldBindJSON(c, req); err != nil {
_ = c.Error(models.Error(errCode.INVALID_PARAMS, err))
return
}

s.Entry(ctx, `[%v]`, req)

ginHelper.SerOPContentf(c, `充值订单拒绝: %d`, req.ID)

if err = s.Reject(ctx, req); err != nil {
ginHelper.Error(c, err)
return
}

c.JSON(errCode.OK, models.Success(gin.H{}))
}
```

业务中只有这一句`ginHelper.SerOPContentf(c, `充值订单拒绝: %d`, req.ID)`
