package server

import (
	"reflect"
	"sync"
)

type value struct {
	value interface{}
	v     reflect.Value
	z     reflect.Value
}

type pool struct{ sync.Pool }

func newPool(elemType reflect.Type) *pool {
	z := reflect.Zero(elemType)
	return &pool{Pool: sync.Pool{New: func() interface{} {
		val := reflect.New(elemType).Interface()
		v := reflect.ValueOf(val).Elem()
		return &value{value: val, v: v, z: z}
	}}}
}

func (p *pool) getValue() *value {
	v := p.Get().(*value)
	v.v.Set(v.z)
	return v
}
