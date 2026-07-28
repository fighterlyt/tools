[TOC]

# 概述

本文介绍了redis分布式锁的特点和使用方法

# 版本

| 版本   | 修改时间                | 修改人     | 修改内容 |
|------|---------------------|---------|------|
| v0.1 | 2022-10-11 08:44:05 | everest | 初步完成 |

# 详述

## 特点

1. 支持自动续期
2. 具备锁持有者概念(也可以关闭)，单个锁只能被持有者释放或者超时自动释放，防止误释放
3. 可对多种行为进行自定义
    * 阻塞，锁被持有
        * 重试次数
        * 重试时间间隔
            * 固定
            * 变化

## 用法

### 概念和类型

定义在**model.go**中

* Locker 锁管理器，用来生成Mutex
* Mutex 锁

### 基本流程

```mermaid
sequenceDiagram 
    participant client as 客户代码
    participant locker as 锁管理器Locker
    participant mutex as 锁Mutex
    
    note over client,client: NewLocker()
    client ->>client: 生成锁管理器
    
    note over client,locker: Locker.GetMutex()
    client ->>locker: 获取锁
    locker -->>client:已获取到锁，尚未加锁
    
    client ->>mutex: Lock() 加锁
    client ->> client :业务代码 
    client -> mutex: UnLock() 释放锁
```

### 注意

Lock 暴露了一个**Valid() 方法**，用于判断锁是否被继续持有，酌情使用

### 续期策略

自动续期是为了防止当执行一个**需要绝对安全的过程时**,防止锁超时被释放

```plantuml
@startuml
concise "线程A" as a
concise "线程B" as b
concise "Redis" as redis

@0
a is 空闲
b is 空闲
redis is 未设置

@100
a is 加锁
b is 等待
redis is 已设置

@300
a is 执行中

@400
redis is 未设置
note top of  redis: redis key超时 
b is 加锁
@enduml
```

也就是说，有可能锁被自动释放了，导致

1. 原来加锁的线程，实际上处于无锁状态
2. 其他线程，可能已经获取到锁

### 参数 AutoExtendStrategy 自动续期策略

通过策略来控制自动续期行为

1. 是否需要续期
    * 通过次数限制
    * 通过总时间限制
2. 续期的时间点，何时检测是否

```mermaid
flowchart TD
    sleep(休眠)
    enoughDuration{总持有时间到达}
    extend(续期)
    exit(退出)
    
    sleep  -->|未到期|enoughDuration
    enoughDuration-->|到期| exit
    enoughDuration -->|未到期|extend
    extend-->sleep
```

* 总续期时间，从第一次加锁开始计时
* 时间点，目前只支持按照锁超时的比例计算

#### 例子

参考测试代码locker_test.go

### GetMutex() 的参数

#### Option

这是自行封装的层次

##### NonExtend

NonExtend 不会自动续期

#### redsync.Option

这是redsync提供的

##### redsync.WithTries

```go
func WithTries(tries int) Option
```

未获取到锁时，重试次数

#### 重试间隔

```go
func WithRetryDelay(delay time.Duration) Option
func WithRetryDelayFunc(delayFunc DelayFunc)  Option
type DelayFunc func(tries int) time.Duration
```

每次重试时的休眠间隔

#### WithGenValueFunc

```go
func WithGenValueFunc(genValueFunc func () (string, error)) Option
```

redsync 使用 指定的**key+随机字符串**作为最终的key，由此实现了持有者的概念，可以指定一个永远返回相同的随机字符串方法，取消持有者概念