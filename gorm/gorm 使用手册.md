[TOC]

# 版本

| 版本  | 修改时间             | 修改人 | 修改内容 |
|-----|------------------|-----|------|
| 0.1 | 2024/6/11 下午4:15 | 高山  | 初步完成 |

# 概述

# 详述

## 自动升级

所有数据只要实现**UpgradeModel**即可

1. Version 版本，不能为空
2. UpgradeData 数据如何升级，返回对应的code,和修改的内容
3. UpgradeType() 升级后的类型，注意要实现Wrap接口，参考测试代码

```go
type Test struct {
*Base
A int64 `gorm:"column:a;comment:a"`
}

func (t Test) Version() string {
return `1.3`
}

func (t Test) UpgradeData(ctx context.Context) (code string, result map[string]any, err error) {
return t.Code, map[string]any{
`a`: fmt.Sprintf(`%d*`, t.A),
}, nil
}
func (Test) TableName() string {
return `upgrade`
}

func (t Test) UpgradeType() UpgradeType {
return Test1{}
}

type Test1 struct {
*Base
A string `gorm:"column:a"`
}

func (Test1) TableName() string {
return `upgrade`
}
func (Test1) Wrap() schema.Tabler {
return Test2{}
}



type Test2 Test1

func (t Test2) TableName() string {
return UpgradeTemp
}
```

Test 是升级前，Test1是升级后，Test2是Test1的分身，用来建表