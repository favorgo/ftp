package ftp

import (
	"context"
	"io"
	"sync"

	"github.com/jlaffaye/ftp"
)

type FtpClient interface {
	WithConnManager(manager ConnManager) FtpClient
	Upload(ctx context.Context, path string, r io.Reader) error
	FileSize(ctx context.Context, path string) (int64, error)
	Rename(ctx context.Context, tmpFileName, finalFileName string) error
	Delete(ctx context.Context, path string) error
	List(ctx context.Context, path string) ([]*ftp.Entry, error)
	Close() error
}

type ftpClient struct {
	manager ConnManager
	mu      sync.RWMutex
	closed  bool
}

func (cli *ftpClient) GetConn() (*ftp.ServerConn, error) {
	cli.mu.RLock()
	defer cli.mu.RUnlock()

	if cli.closed || cli.manager == nil {
		return nil, ErrClientClosed
	}

	return cli.manager.Acquire()
}

func (cli *ftpClient) ReleaseConn(conn *ftp.ServerConn) {
	cli.mu.RLock()
	defer cli.mu.RUnlock()

	if !cli.closed && cli.manager != nil {
		cli.manager.Release(conn)
	}
}

func (cli *ftpClient) WithConnManager(manager ConnManager) FtpClient {
	cli.mu.Lock()
	defer cli.mu.Unlock()

	if !cli.closed {
		cli.manager = manager
	}

	return cli
}

func (cli *ftpClient) Upload(ctx context.Context, path string, r io.Reader) error {
	conn, err := cli.GetConn()
	if err != nil {
		return err
	}
	defer cli.ReleaseConn(conn)

	return conn.Stor(path, r)
}

func (cli *ftpClient) FileSize(ctx context.Context, path string) (int64, error) {
	conn, err := cli.GetConn()
	if err != nil {
		return 0, err
	}
	defer cli.ReleaseConn(conn)

	return conn.FileSize(path)
}

func (cli *ftpClient) Rename(ctx context.Context, tmpFileName, finalFileName string) error {
	conn, err := cli.GetConn()
	if err != nil {
		return err
	}
	defer cli.ReleaseConn(conn)

	return conn.Rename(tmpFileName, finalFileName)
}

func (cli *ftpClient) Delete(ctx context.Context, path string) error {
	conn, err := cli.GetConn()
	if err != nil {
		return err
	}
	defer cli.ReleaseConn(conn)

	return conn.Delete(path)
}

func (cli *ftpClient) List(ctx context.Context, path string) ([]*ftp.Entry, error) {
	conn, err := cli.GetConn()
	if err != nil {
		return nil, err
	}
	defer cli.ReleaseConn(conn)

	return conn.List(path)
}

func (cli *ftpClient) Close() error {
	cli.mu.Lock()
	defer cli.mu.Unlock()

	if cli.closed {
		return nil
	}

	cli.closed = true

	if cli.manager != nil {
		return cli.manager.Close()
	}

	return nil
}

func NewFtpClient() FtpClient {
	return &ftpClient{}
}
