package jsondto

import (
	json "github.com/json-iterator/go"
)

var (
	api = json.Config{
		EscapeHTML:                    true,  // true default
		UseNumber:                     true,  // true int64
		CaseSensitive:                 true,  // true faster
		ValidateJsonRawMessage:        false, // false default
		ObjectFieldMustBeSimpleString: false, // false DTO have lowerCamelCase names
	}.Froze()
	dto = json.Config{
		EscapeHTML:                    true,  // true default
		UseNumber:                     true,  // true int64
		CaseSensitive:                 true,  // true faster
		ValidateJsonRawMessage:        false, // false default
		ObjectFieldMustBeSimpleString: true,  // true DTO shouldn't have escaped names
	}.Froze()
)

func init() {
	api.RegisterExtension(
		encodeExt{},
	)
	api.RegisterExtension(
		&timeExt{},
	)
	dto.RegisterExtension(&timeExt{})
	dto.RegisterExtension(&encodeExt{})
	dto.RegisterExtension(NewDecodeExt(dto))
}
