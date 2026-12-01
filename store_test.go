package main

import (
	"bytes"
	"testing"
)

func DefaultPathTransformFunc(key string) string {

	return "tests"
}

func TestStore(t *testing.T) {

	opts := StoreOpts{
		PathTransformFunc: DefaultPathTransformFunc,
	}

	s := NewStore(opts)

	data := bytes.NewReader([]byte("Some byte here in the test"))

	if err := s.writeStream("Myspecialfolder", data); err != nil {
		t.Error(err)
	}

}
