package ftp

import "time"

type FtpOption struct {
	poolSize    int32
	address     string
	username    string
	password    string
	dialTimeout time.Duration
	shutTimeout time.Duration
}

type Option func(*FtpOption)

func WithPoolSize(poolSize int32) Option {
	return func(option *FtpOption) {
		option.poolSize = poolSize
	}
}

func WithAddress(address string) Option {
	return func(option *FtpOption) {
		option.address = address
	}
}

func WithUsername(username string) Option {
	return func(option *FtpOption) {
		option.username = username
	}
}

func WithPassword(password string) Option {
	return func(option *FtpOption) {
		option.password = password
	}
}

func WithDialTimeout(dialTimeout time.Duration) Option {
	return func(option *FtpOption) {
		option.dialTimeout = dialTimeout
	}
}

func WithShutTimeout(shutTimeout time.Duration) Option {
	return func(option *FtpOption) {
		option.shutTimeout = shutTimeout
	}
}
