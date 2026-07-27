package gorm

// Operator 操作符
type Operator string

// 注意：添加一个操作符，必需修改下方的Scala()的方法
const (
	OperatorEQ    Operator = `=`
	OperatorNE    Operator = `!=`
	OperatorIN    Operator = `in`
	OperatorNIN   Operator = `not in`
	OperatorLIKE  Operator = `like`
	OperatorNLIKE Operator = `not like`
	OperatorGTE   Operator = `>=`
	OperatorGT    Operator = `>`
	OperatorLT    Operator = `<`
	OperatorLTE   Operator = `<=`
)

func (o Operator) Scala() bool {
	switch o {
	case OperatorLIKE, OperatorNLIKE, OperatorEQ, OperatorNE, OperatorGTE, OperatorGT, OperatorLT, OperatorLTE:
		return true
	default:
		return false
	}
}

// MathOperator 数学操作符
type MathOperator string

const (
	// MathAdd +
	MathAdd MathOperator = `+`
	// MathSubtract -
	MathSubtract MathOperator = `-`
	// MathDiv 除法
	MathDiv MathOperator = `/`
	// MathMulti 乘法
	MathMulti MathOperator = `*`
	// MathIntDiv 整除
	MathIntDiv MathOperator = `DIV`
)

type Char string

const (
	CharWildCardAny = `%`
)

func Contains(value string) string {
	return CharWildCardAny + value + CharWildCardAny
}

func HasPrefix(value string) string {
	return CharWildCardAny + value
}

func HasSuffix(value string) string {
	return value + CharWildCardAny
}
