package jsondto

import (
	"unsafe"

	json "github.com/json-iterator/go"
)

type RawMessage = json.RawMessage

type decoderFn func([]byte, unsafe.Pointer) error

// UnmarshalJSON декодирует json как encoding/json.Unmarshal()
func UnmarshalJSON(data []byte, v interface{}) error {
	return api.Unmarshal(data, v)
}

// MarshalJSON кодирует json как encoding/json.Marshal()
func MarshalJSON(v interface{}) ([]byte, error) {
	return api.Marshal(v)
}

// DecodeDTO декодирует message структуру из json
func DecodeDTO(b []byte, obj interface{}) error {
	return dto.Unmarshal(b, obj)
}

// EncodeDTO кодирует message структуру в json
func EncodeDTO(v interface{}) ([]byte, error) {
	return dto.Marshal(v)
}
