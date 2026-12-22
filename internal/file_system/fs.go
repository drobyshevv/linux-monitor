package file_system

import "golang.org/x/sys/unix"

type FS struct {
	statfs unix.Statfs_t
}

func NewFileSystem() *FS {
	return &FS{}
}

type Metrics struct {
	Total     uint64
	Free      uint64
	Available uint64
	Used      uint64
}

func (fs *FS) Collect() (Metrics, error) {
	err := unix.Statfs("/", &fs.statfs)
	if err != nil {
		return Metrics{}, err
	}
	m := Metrics{}

	m.Total = fs.statfs.Blocks * uint64(fs.statfs.Bsize)
	m.Free = fs.statfs.Bfree * uint64(fs.statfs.Bsize)
	m.Available = fs.statfs.Bavail * uint64(fs.statfs.Bsize)
	m.Used = m.Total - m.Free

	return m, nil
}
