package ftp

import (
	"context"
	"log"
	"sync/atomic"
	"time"

	"github.com/jlaffaye/ftp"
	"golang.org/x/sync/errgroup"
)

type FtpConnPool interface {
	Get() (*ftp.ServerConn, error)
	Put(*ftp.ServerConn)
	Len() int
	Close()
}

type ftpPool struct {
	option *FtpOption
	cache  chan *ftp.ServerConn
	active int32
	closed int32
}

func (p *ftpPool) Get() (*ftp.ServerConn, error) {
	// 检查连接池是否已关闭
	if atomic.LoadInt32(&p.closed) == 1 {
		return nil, ErrPoolClosed
	}

	var conn *ftp.ServerConn
	var err error

	timer := time.NewTimer(5 * time.Second)
	select {
	case conn = <-p.cache:
		timer.Stop()
	case <-timer.C:
		err = ErrGetConnTimeout
	}

	if conn != nil {
		atomic.AddInt32(&p.active, 1)
	}

	return conn, err
}

func (p *ftpPool) Put(conn *ftp.ServerConn) {
	// 检查连接池是否已关闭
	if atomic.LoadInt32(&p.closed) == 1 {
		if conn != nil {
			_ = conn.Quit()
		}
		return
	}

	// 检查连接是否有效
	if conn != nil && p.isConnValid(conn) {
		select {
		case p.cache <- conn:
			// 成功归还连接
		default:
			// 缓存已满，关闭多余连接
			_ = conn.Quit()
		}
	}

	atomic.AddInt32(&p.active, -1)
}

func (p *ftpPool) Len() int {
	return len(p.cache)
}

func (p *ftpPool) Active() int {
	return int(atomic.LoadInt32(&p.active))
}

func (p *ftpPool) Close() {
	// 使用CAS确保只关闭一次
	if !atomic.CompareAndSwapInt32(&p.closed, 0, 1) {
		return
	}

	// 安全地关闭所有连接
	close(p.cache)
	for conn := range p.cache {
		if conn != nil {
			if err := conn.Quit(); err != nil {
				log.Printf("ftp quit error: %v", err)
			}
		}
	}
}

func (p *ftpPool) isConnValid(conn *ftp.ServerConn) bool {
	// 可以通过执行简单命令检查连接是否有效
	_, err := conn.CurrentDir()
	return err == nil
}

func (p *ftpPool) InitConn(ctx context.Context) (*ftp.ServerConn, error) {
	conn, err := ftp.Dial(p.option.address,
		ftp.DialWithContext(ctx),
		ftp.DialWithTimeout(p.option.dialTimeout),
		ftp.DialWithShutTimeout(p.option.shutTimeout),
	)
	if err != nil {
		return nil, err
	}

	if err := conn.Login(p.option.username, p.option.password); err != nil {
		return nil, err
	}

	return conn, nil
}

func NewFtpConnPool(options ...Option) (FtpConnPool, error) {
	o := &FtpOption{}

	for _, option := range options {
		option(o)
	}

	pool := &ftpPool{
		option: o,
		cache:  make(chan *ftp.ServerConn, o.poolSize),
	}

	var (
		eg  errgroup.Group
		ctx = context.Background()
	)

	for i := 0; i < int(pool.option.poolSize); i++ {
		eg.TryGo(func() error {
			conn, err := pool.InitConn(ctx)
			if err != nil {
				return err
			}
			pool.cache <- conn
			return nil
		})
	}

	if err := eg.Wait(); err != nil {
		return nil, err
	}

	return pool, nil
}
