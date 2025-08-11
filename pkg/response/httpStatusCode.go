package response

const (
	ErrorDemo = 20000
	ErrInvalidToken = 30003
)


var msg = map[int]string{
	ErrorDemo: "demo",
	ErrInvalidToken: "invalid accesstoken",
}