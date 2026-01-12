package def

type ErrorType uint
type ErrorMsg string
type CustomErr struct {
	Code ErrorType
	Msg  string
	error
}
