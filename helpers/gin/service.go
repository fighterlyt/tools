package gin

type Service interface {
	HTTP() []*Handler
}
