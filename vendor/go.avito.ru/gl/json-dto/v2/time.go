package jsondto

import (
	"errors"
	"time"
	"unsafe"

	jsoniter "github.com/json-iterator/go"
	"github.com/modern-go/reflect2"
)

const (
	defaultFormat = "2006-01-02T15:04:05.000Z07:00"
)

type timeExt struct {
	jsoniter.DummyExtension
}

func (ext *timeExt) CreateDecoder(typ reflect2.Type) jsoniter.ValDecoder {
	if ok, isPtr := isTime(typ); ok {
		return &funcDecoder{fun: func(ptr unsafe.Pointer, iter *jsoniter.Iterator) {

			str := iter.ReadString()
			if iter.Error != nil {
				return
			}

			if str == "" {
				iter.Error = errors.New("time string can not be empty")
				return
			}

			var t *time.Time

			tmp, err := time.Parse(defaultFormat, str)
			if err != nil {
				iter.Error = err
				return
			}
			t = &tmp

			if isPtr {
				tpp := (**time.Time)(ptr)
				*tpp = t
			} else {
				tp := (*time.Time)(ptr)
				if tp != nil {
					*tp = *t
				}
			}
		}}
	}
	return nil
}

func isTime(typ reflect2.Type) (time bool, ptr bool) {
	var isPtr bool
	typeName := typ.String()
	if typeName == "time.Time" {
		isPtr = false
	} else if typeName == "*time.Time" {
		isPtr = true
	} else {
		return false, false
	}
	return true, isPtr
}

func (ext *timeExt) CreateEncoder(typ reflect2.Type) jsoniter.ValEncoder {
	if ok, isPtr := isTime(typ); ok {
		return &funcEncoder{isPtr: isPtr, fun: func(ptr unsafe.Pointer, stream *jsoniter.Stream) {
			var tp *time.Time
			if isPtr {
				tpp := (**time.Time)(ptr)
				tp = *(tpp)
			} else {
				tp = (*time.Time)(ptr)
			}

			if tp != nil {
				str := tp.Format(defaultFormat)
				stream.WriteString(str)
			}
		}}
	}
	return nil
}

type funcDecoder struct {
	fun jsoniter.DecoderFunc
}

func (decoder *funcDecoder) Decode(ptr unsafe.Pointer, iter *jsoniter.Iterator) {
	decoder.fun(ptr, iter)
}

type funcEncoder struct {
	isPtr bool
	fun   jsoniter.EncoderFunc
}

func (encoder *funcEncoder) Encode(ptr unsafe.Pointer, stream *jsoniter.Stream) {
	encoder.fun(ptr, stream)
}

func (encoder *funcEncoder) IsEmpty(ptr unsafe.Pointer) bool {
	var tp *time.Time
	if encoder.isPtr {
		tpp := (**time.Time)(ptr)
		tp = *(tpp)
	} else {
		tp = (*time.Time)(ptr)
	}
	return tp == nil
}
