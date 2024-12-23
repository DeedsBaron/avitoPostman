package client

import (
	jsondto "go.avito.ru/gl/json-dto/v2"
)

var defaultDecoder = jsonDTODecoder{}

type jsonDTODecoder struct{}

func (d jsonDTODecoder) DecodeDTO(b []byte, obj interface{}) error {
	return jsondto.DecodeDTO(b, obj)
}
