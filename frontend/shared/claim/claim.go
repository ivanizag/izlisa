/*
Package claim has each izlisa keep the files it writes on to itself: two of them
on the same disk image would ruin it. A Lisa has its disks in memory and writes
all of the file, which replaces the one there, so it is not the image that is
locked but a file for it in a folder that all of them know. The system lets go
of the locks of a program that ends, however it does.
*/
package claim

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/gofrs/flock"
)

// ErrTaken is that another izlisa has the file
var ErrTaken = errors.New("is in use by another izlisa")

// Claims are the files this izlisa has
type Claims struct {
	folder string
	held   map[string]*flock.Flock
}

// New has nothing yet. The folder is the one all share.
func New() (*Claims, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	return in(filepath.Join(cache, "izlisa", "claims"))
}

func in(folder string) (*Claims, error) {
	return &Claims{folder: folder, held: map[string]*flock.Flock{}}, os.MkdirAll(folder, 0o700)
}

// lockOf is the file that is locked for another, whatever way that is named
func (c *Claims) lockOf(file string) string {
	if whole, err := filepath.Abs(file); err == nil {
		file = whole
	}
	if target, err := filepath.EvalSymlinks(file); err == nil {
		file = target
	} else if folder, err := filepath.EvalSymlinks(filepath.Dir(file)); err == nil {
		// It may be still to be made
		file = filepath.Join(folder, filepath.Base(file))
	}
	if runtime.GOOS != "linux" {
		file = strings.ToLower(file)
	}
	sum := sha256.Sum256([]byte(file))
	return filepath.Join(c.folder, hex.EncodeToString(sum[:16]))
}

// Take gets some files, or none of them if another izlisa has one
func (c *Claims) Take(files ...string) error {
	var taken []string
	for _, file := range files {
		name := c.lockOf(file)
		if c.held[name] != nil {
			continue
		}
		lock := flock.New(name)
		locked, err := lock.TryLock()
		if err == nil && !locked {
			err = fmt.Errorf("%v %w", file, ErrTaken)
		}
		if err != nil {
			lock.Close()
			for _, name := range taken {
				c.letGo(name)
			}
			return err
		}
		c.held[name] = lock
		taken = append(taken, name)
	}
	return nil
}

// Keep lets go of all but some
func (c *Claims) Keep(files ...string) {
	var names []string
	for _, file := range files {
		names = append(names, c.lockOf(file))
	}
	for name := range c.held {
		if !slices.Contains(names, name) {
			c.letGo(name)
		}
	}
}

func (c *Claims) letGo(name string) {
	c.held[name].Close()
	delete(c.held, name)
}

// IsTaken tells whether another izlisa has a file
func (c *Claims) IsTaken(file string) bool {
	name := c.lockOf(file)
	if c.held[name] != nil {
		return false
	}
	// Without a lock there has never been anybody
	if _, err := os.Stat(name); err != nil {
		return false
	}
	lock := flock.New(name)
	defer lock.Close()
	locked, err := lock.TryLock()
	return err == nil && !locked
}
