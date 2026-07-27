package gorm

// ListArgument 列表查询参数
type ListArgument struct {
	Query     Scope
	Pre       Scope
	Order     string
	NeedCount bool
}

/*
NewListArgument 新建列表查询参数
参数:
*	order        	string  排序
*	query        	Scope	  过滤条件
*	needCount    	bool    是否需要计数
*	pre          	Scope	  前置条件
返回值:
*	*ListArgument	*ListArgument	参数
*/
func NewListArgument(order string, query Scope, needCount bool, pre Scope) *ListArgument {
	return &ListArgument{
		Order:     order,
		Query:     query,
		NeedCount: needCount,
		Pre:       pre,
	}
}
