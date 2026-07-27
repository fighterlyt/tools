package gorm

type NeedFunc[T any] func(t T) bool

func AlwaysNeed[T any](_ T) bool {
	return true
}

func NeedSliceNotEmpty[T any](t []T) bool {
	return len(t) > 0
}

func NeedPointerNotNil[T any](t *T) bool {
	return t != nil
}
