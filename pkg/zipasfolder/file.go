package zipasfolder

import (
	"io"
	"io/fs"

	"emperror.dev/errors"
)

func NewFile(fileInfo fs.FileInfo, rc io.ReadCloser, lock *Mutex) *File {
	return &File{
		ReadCloser: rc,
		lock:       lock,
		fileInfo:   fileInfo,
	}
}

type File struct {
	io.ReadCloser
	lock     *Mutex
	fileInfo fs.FileInfo
}

func (rcm *File) Stat() (fs.FileInfo, error) {
	return rcm.fileInfo, nil
}

func (rcm *File) Close() error {
	defer rcm.lock.Unlock()
	return errors.WithStack(rcm.ReadCloser.Close())
}

var _ fs.File = &File{}
