package main

import (
	"bytes"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"log"
	"os"
	"strings"
)

const DefaultRootFolderName = "globalnetwork"

func CASPathTransformFunc(key string) PathKey {

	hash := sha1.Sum([]byte(key))

	hashStr := hex.EncodeToString(hash[:])

	blocksize := 5
	sliceLen := len(hashStr) / blocksize

	paths := make([]string, sliceLen)

	for i := 0; i < sliceLen; i++ {

		from, to := i*blocksize, (i*blocksize)+blocksize

		paths[i] = hashStr[from:to]

	}

	return PathKey{
		PathName: strings.Join(paths, "/"),
		FileName: hashStr,
	}

}

type TransformStoreFunc func(string) PathKey

type PathKey struct {
	PathName string
	FileName string
}

func (p PathKey) FullPath() string {
	return fmt.Sprintf("%s/%s", p.PathName, p.FileName)
}

func (p PathKey) FirstPathName() string {

	paths := strings.Split(p.PathName, "/")

	if len(paths) == 0 {
		return ""
	}

	return paths[0]
}

type StoreOpts struct {
	Root              string
	PathTransformFunc TransformStoreFunc
}

type Store struct {
	StoreOpts
}

var DefaultPathTransformFunc = func(key string) PathKey {

	return PathKey{
		FileName: key,
		PathName: key,
	}

}

func NewStore(opts StoreOpts) *Store {

	if opts.PathTransformFunc == nil {
		opts.PathTransformFunc = DefaultPathTransformFunc

	}

	if len(opts.Root) == 0 {

		opts.Root = DefaultRootFolderName

	}

	return &Store{
		StoreOpts: opts,
	}

}

func (s *Store) Has(key string) bool {

	pathKey := s.PathTransformFunc(key)

	fullPathWithRoot := fmt.Sprintf("%s/%s", s.Root, pathKey.FullPath())

	_, err := os.Stat(fullPathWithRoot)

	return err != fs.ErrNotExist

}

func (s *Store) Delete(key string) error {

	pathKey := s.PathTransformFunc(key)

	fullPathWithRoot := fmt.Sprintf("%s/%s", s.Root, pathKey.FullPath())

	defer func() {
		log.Printf("deleted [%s] from disk", fullPathWithRoot)
	}()

	return os.RemoveAll(fullPathWithRoot)

}

func (s *Store) Read(key string) (io.Reader, error) {

	f, err := s.readStream(key)

	if err != nil {

		return nil, err

	}

	defer f.Close()

	buf := new(bytes.Buffer)

	_, err = io.Copy(buf, f)

	return buf, err

}

func (s *Store) readStream(key string) (io.ReadCloser, error) {

	pathKey := s.PathTransformFunc(key)

	fullPathWithRoot := fmt.Sprintf("%s/%s", s.Root, pathKey.FullPath())

	return os.Open(fullPathWithRoot)

}

func (s *Store) writeStream(key string, r io.Reader) error {

	pathKey := s.PathTransformFunc(key)

	pathNameWithRoot := fmt.Sprintf("%s/%s", s.Root, pathKey.PathName)

	if err := os.MkdirAll(pathNameWithRoot, os.ModePerm); err != nil {
		return err
	}

	buf := new(bytes.Buffer)

	if _, err := io.Copy(buf, r); err != nil {

		return err
	}

	fullPath := pathKey.FullPath()
	fullPathWithRoot := fmt.Sprintf("%s/%s", s.Root, fullPath)

	f, err := os.Create(fullPathWithRoot)

	if err != nil {
		return err
	}

	n, err := io.Copy(f, buf)

	if err != nil {

		return err

	}

	log.Printf("written (%d) bytes to disk : %s", n, fullPathWithRoot)

	return nil

}
