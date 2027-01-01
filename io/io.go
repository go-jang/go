package io

import (
	"io"
)

// CloseQuietly closes a non-nil resource, ignoring returned errors.
func CloseQuietly[T any, C interface {
	*T
	io.Closer
}](closer C) {
	if closer != nil {
		_ = closer.Close()
	}
}
