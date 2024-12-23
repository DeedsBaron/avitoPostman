package jsondto

import (
	"unsafe"

	json "github.com/json-iterator/go"
	"github.com/modern-go/reflect2"
)

type encodeExt struct {
	json.EncoderExtension
}

func (ext encodeExt) DecorateEncoder(t reflect2.Type, e json.ValEncoder) json.ValEncoder {
	if t, ok := t.(*reflect2.UnsafeSliceType); ok {
		return sliceEncoder{ValEncoder: e, typ: t}
	}

	if t, ok := t.(*reflect2.UnsafeMapType); ok {
		return mapEncoder{ValEncoder: e, typ: t}
	}

	return e
}

type sliceEncoder struct {
	json.ValEncoder
	typ *reflect2.UnsafeSliceType
}

func (e sliceEncoder) Encode(ptr unsafe.Pointer, stream *json.Stream) {
	if e.typ.UnsafeIsNil(ptr) {
		stream.WriteEmptyArray() // "[]" for nil slice
		return
	}
	e.ValEncoder.Encode(ptr, stream)
}

type mapEncoder struct {
	json.ValEncoder
	typ *reflect2.UnsafeMapType
}

func (e mapEncoder) Encode(ptr unsafe.Pointer, stream *json.Stream) {
	if e.typ.UnsafeIsNil(ptr) {
		stream.WriteEmptyObject() // "{}" for nil map
		return
	}
	e.ValEncoder.Encode(ptr, stream)
}
