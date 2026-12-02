package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"testing"
)

func DefaultPathTransformFunc(key string) string {

	return "tests"
}

func TestPathTransformFunc(t *testing.T) {

	key := "momsbestpicture"

	pathname := CASPathTransformFunc(key)

	fmt.Println(pathname)

}

func TestStore(t *testing.T) {

	opts := StoreOpts{
		PathTransformFunc: CASPathTransformFunc,
	}

	s := NewStore(opts)

	key := "sinabest"

	data := []byte("Some byte here in the test")

	if err := s.writeStream(key, bytes.NewReader(data)); err != nil {
		t.Error(err)
	}

	r, err := s.Read(key)

	if err != nil {

		t.Error(err)

	}

	b, _ := io.ReadAll(r)

	fmt.Println(string(b))

	if string(b) != string(data) {

		t.Errorf("want %s have %s", data, b)

	}

	if err := s.Delete(key); err != nil {
		t.Error(err)
	}
	test := s.Has(key)

	log.Printf("this is the existence: %v", test)

}
