package di

import "errors"

var (
	// Injector and Binder
	ErrObjectTypeAlreadyExists = errors.New("object with this type already exists")
	ErrObjectNameAlreadyExists = errors.New("object with this instance name already exists")
	ErrObjectTypeNotExists     = errors.New("object with this type already does not exists")
	ErrObjectNameNotExists     = errors.New("object with this instance name does not exists")

	ErrArgumentIsNotStruct = errors.New("argument is not struct")
)
