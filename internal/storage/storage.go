package storage

import "errors"

var ErrURLAlreadyExists = errors.New("URL already exists")
var ErrURLNotFound = errors.New("URL not found")
