package ftp

import "github.com/jlaffaye/ftp"

// ConnManager 连接管理器接口
type ConnManager interface {
	// Acquire 获取连接
	Acquire() (*ftp.ServerConn, error)

	// Release 释放连接
	Release(conn *ftp.ServerConn)

	// Close 关闭连接管理器
	Close() error
}

// SharedConnManager 共享连接管理器
type SharedConnManager struct {
	conn *ftp.ServerConn
}

func NewSharedConnManager(conn *ftp.ServerConn) *SharedConnManager {
	return &SharedConnManager{conn: conn}
}

func (m *SharedConnManager) Acquire() (*ftp.ServerConn, error) {
	return m.conn, nil
}

func (m *SharedConnManager) Release(conn *ftp.ServerConn) {
	// 共享连接不需要释放
}

func (m *SharedConnManager) Close() error {
	// 共享连接不由管理器负责关闭
	return nil
}

// PoolConnManager 连接池管理器
type PoolConnManager struct {
	pool FtpConnPool
}

func NewPoolConnManager(pool FtpConnPool) *PoolConnManager {
	return &PoolConnManager{pool: pool}
}

func (m *PoolConnManager) Acquire() (*ftp.ServerConn, error) {
	conn, err := m.pool.Get()
	if err != nil {
		return nil, err
	}

	if conn == nil {
		return nil, ErrNoConnection
	}
	return conn, nil
}

func (m *PoolConnManager) Release(conn *ftp.ServerConn) {
	m.pool.Put(conn)
}

func (m *PoolConnManager) Close() error {
	m.pool.Close()
	return nil
}
