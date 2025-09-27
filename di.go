package di

import (
	"reflect"
)

type InstanceBinding map[reflect.Type]any
type ClassNameBinding map[string]any

var (
	instance  = InstanceBinding{}
	className = ClassNameBinding{}
)

type Binder interface {
	BindInstance(object any) error
	BindClassName(instanceName string, object any) error
}

type Injector interface {
	Get(objectType reflect.Type) (any, error)
	GetClassName(className string) (any, error)
}

type binder struct{}
type injector struct{}

func (b *binder) BindInstance(object any) error {
	classType := reflect.TypeOf(object)
	_, exists := instance[classType]
	if exists {
		return ErrObjectTypeAlreadyExists
	}
	instance[classType] = object
	return nil
}

func (b *binder) BindClassName(instanceName string, object any) error {
	_, exists := className[instanceName]
	if exists {
		return ErrObjectNameAlreadyExists
	}
	className[instanceName] = object
	return nil
}

func (i *injector) Get(objectType reflect.Type) (any, error) {
	object, exists := instance[objectType]
	if !exists {
		return nil, ErrObjectNameNotExists
	}
	return object, nil
}

func (i *injector) GetClassName(instanceName string) (any, error) {
	object, exists := className[instanceName]
	if !exists {
		return nil, ErrObjectNameNotExists
	}
	return object, nil
}

var (
	injectorObj = &injector{}
	binderObj   = &binder{}
)
