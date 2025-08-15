package error

type ErrCheckCodeNotEqual struct {
	Msg string
}

func (e ErrCheckCodeNotEqual) Error() string {
	return e.Msg
}

func IsErrCheckCOdeNotEqual(err error) bool {
	_, ok := err.(ErrCheckCodeNotEqual)
	return ok
}

type ErrUserLoginFail struct {
	Msg string
}

func (e ErrUserLoginFail) Error() string {
	return e.Msg
}

func IsErrUserLoginFail(err error) bool {
	_, ok := err.(ErrUserLoginFail)
	return ok
}
