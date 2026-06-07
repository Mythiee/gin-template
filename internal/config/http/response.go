package http

type MSG string

const (
	SuccessMsg MSG = "ok"
	FailMsg    MSG = "error"
)

type Response struct {
	Code int
	Msg  MSG
	Data interface{}
}
