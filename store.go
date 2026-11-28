package main

import (
	"io"
	"log"
	"os"
)

type TransformStoreFunc func(string) string

type StoreOpts struct {
	PathTransformFunc TransformStoreFunc
}

type Store struct {
	StoreOpts
}

func NewStore(opts StoreOpts) *Store {

	return &Store{
		StoreOpts: opts,
	}

}

func (s *Store) writeStream(key string, r io.Reader) error {

	pathName := s.PathTransformFunc(key)

	if err := os.MkdirAll(pathName, os.ModePerm); err != nil {
		return err
	}

	filename := "somefilename"

	pathAndFileName := pathName + "/" + filename

	f, err := os.Create(pathAndFileName)

	if err != nil {
		return err
	}

	n, err := io.Copy(f, r)

	if err != nil {

		return err

	}

	log.Printf("written (%d) bytes to disk : %s", n, pathAndFileName)

	return nil

}
