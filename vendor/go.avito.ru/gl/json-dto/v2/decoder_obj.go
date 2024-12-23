package jsondto

import (
	"fmt"
	"strings"
	"sync"
	"unsafe"

	json "github.com/json-iterator/go"
	"github.com/modern-go/reflect2"
)

type decodeExt struct {
	json.DecoderExtension
	mu  sync.RWMutex
	api json.API
}

func NewDecodeExt(api json.API) *decodeExt {
	return &decodeExt{
		DecoderExtension: make(map[reflect2.Type]json.ValDecoder),
		api:              api,
	}
}

func (ext *decodeExt) CreateDecoder(typ reflect2.Type) json.ValDecoder {
	if structType, ok := typ.(*reflect2.UnsafeStructType); ok && !structType.IsNullable() {
		if d := ext.getCached(structType); d != nil {
			return d
		}

		d := &objDecoder{}
		d.mu.Lock()
		defer d.mu.Unlock()

		// сетим в кэш с заблокированными филдами
		ext.setCached(structType, d)
		d.fields = ext.getFields(structType)

		return d
	}

	return nil
}

func (ext *decodeExt) getCached(structType *reflect2.UnsafeStructType) json.ValDecoder {
	ext.mu.RLock()
	defer ext.mu.RUnlock()

	return ext.DecoderExtension[structType]
}

func (ext *decodeExt) setCached(structType *reflect2.UnsafeStructType, d json.ValDecoder) {
	ext.mu.Lock()
	defer ext.mu.Unlock()

	ext.DecoderExtension[structType] = d
}

func (ext *decodeExt) getFields(structType *reflect2.UnsafeStructType) map[string]fieldDecoder {
	fields := make(map[string]fieldDecoder)
	for i := 0; i < structType.NumField(); i++ {
		structField := structType.Field(i)
		tag, ok := structField.Tag().Lookup("json")
		if !ok || tag == "-" {
			continue
		}

		index := strings.Index(tag, ",")
		if index >= 0 {
			tag = tag[0:index]
		}

		fieldType, isPointer := structField.Type(), false
		if ptrType, ok := fieldType.(*reflect2.UnsafePtrType); ok {
			fieldType, isPointer = ptrType.Elem(), true
		}

		fields[tag] = fieldDecoder{
			field:     structField,
			decoder:   ext.api.DecoderOf(reflect2.PtrTo(fieldType)),
			fieldType: fieldType,
			isPointer: isPointer,
		}
	}

	return fields
}

type objDecoder struct {
	mu     sync.RWMutex
	fields map[string]fieldDecoder
}

func (d *objDecoder) getFields() map[string]fieldDecoder {
	d.mu.RLock()
	defer d.mu.RUnlock()

	return d.fields
}

func (d *objDecoder) hasField(field string) bool {
	d.mu.RLock()
	defer d.mu.RUnlock()

	_, ok := d.fields[field]

	return ok
}

func (d *objDecoder) decode(field string, ptr unsafe.Pointer, iter *json.Iterator) {
	d.mu.RLock()
	decoder := d.fields[field]
	d.mu.RUnlock()

	decoder.Decode(ptr, iter)
}

type fieldDecoder struct {
	field     reflect2.StructField
	decoder   json.ValDecoder
	fieldType reflect2.Type
	isPointer bool
}

func (f *fieldDecoder) Decode(ptr unsafe.Pointer, iter *json.Iterator) {
	if !f.isPointer {
		fieldPtr := f.field.UnsafeGet(ptr)
		f.decoder.Decode(fieldPtr, iter)
		return
	}

	newPtr := f.fieldType.UnsafeNew()
	f.decoder.Decode(newPtr, iter)
	f.field.UnsafeSet(ptr, unsafe.Pointer(&newPtr))
}

func (f *fieldDecoder) IsNullable() bool {
	return f.isPointer || f.fieldType.IsNullable()
}

func (d *objDecoder) Decode(ptr unsafe.Pointer, iter *json.Iterator) {
	present := map[string]struct{}{}
	iter.ReadObjectCB(func(iter *json.Iterator, field string) bool {
		if !d.hasField(field) {
			iter.Skip()
			return true
		}

		if iter.ReadNil() {
			return true
		}

		present[field] = struct{}{}
		d.decode(field, ptr, iter)

		return true
	})

	for name, field := range d.getFields() {
		if _, ok := present[name]; !ok && !field.IsNullable() {
			iter.ReportError("Decode", fmt.Sprintf("field '%s' is required", name))
		}
	}
}
