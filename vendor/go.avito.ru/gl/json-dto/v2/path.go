package jsondto

import (
	"github.com/modern-go/reflect2"
)

type path struct {
	prefix   string
	decoders []pathDecoder
}

type pathDecoder struct {
	typ     reflect2.Type
	decoder decoderFn
}

func (p *path) appendType(typ reflect2.Type, d decoderFn) path {
	return path{
		prefix:   p.prefix,
		decoders: append(append(p.decoders[:0:0], p.decoders...), pathDecoder{typ, d}),
	}
}

func (p *path) appendPrefix(s string) path {
	return path{
		prefix:   p.prefix + s,
		decoders: p.decoders,
	}
}

func (p *path) decoderOf(typ reflect2.Type) decoderFn {
	for i := len(p.decoders) - 1; i >= 0; i-- {
		if p.decoders[i].typ.RType() == typ.RType() {
			return p.decoders[i].decoder
		}
	}
	return nil
}
