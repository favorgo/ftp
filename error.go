package ftp

import "io"

var (
	ErrClientClosed = &FtpClientError{Op: "client", Err: io.ErrClosedPipe}
	ErrNoConnection = &FtpClientError{Op: "connection", Err: io.EOF}
)

type FtpClientError struct {
	Op  string
	Err error
}

func (e *FtpClientError) Error() string {
	if e.Err != nil {
		return "ftp client " + e.Op + ": " + e.Err.Error()
	}
	return "ftp client " + e.Op + ": unknown error"
}

func (e *FtpClientError) Unwrap() error {
	return e.Err
}

// 错误定义
var (
	ErrPoolClosed     = &PoolError{"connection pool is closed"}
	ErrGetConnTimeout = &PoolError{"get connection timeout"}
)

type PoolError struct {
	msg string
}

func (e *PoolError) Error() string {
	return e.msg
}
