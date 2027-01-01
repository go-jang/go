package io_test

import (
	"errors"
	"testing"

	"github.com/go-jang/go/io"
)

type testCloser struct {
	closed bool
	err    error
}

func (this *testCloser) Close() error {
	this.closed = true
	return this.err
}

func TestCloseQuietly(t *testing.T) {
	closer := &testCloser{}
	io.CloseQuietly(closer)

	if !closer.closed {
		t.Fatal("Resource was not closed")
	}
}

func TestCloseQuietlyWithError(t *testing.T) {
	closer := &testCloser{err: errors.New("Close failed")}
	io.CloseQuietly(closer)

	if !closer.closed {
		t.Fatal("Resource was not closed")
	}
}

func TestCloseQuietlyWithNil(t *testing.T) {
	var closer *testCloser
	io.CloseQuietly(closer)
}

func TestCloseQuietlyWithTypedNil(t *testing.T) {
	var closer *testCloser
	io.CloseQuietly(closer)
}
