package client

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"reflect"

	jsondto "go.avito.ru/gl/json-dto/v2"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

type responseBox struct {
	Result jsondto.RawMessage `json:"result,omitempty"` // protocol out DTO + core/soa result
	Error  *responseBoxError  `json:"error,omitempty"`  // protocol + core/soa
}

type responseBoxError struct {
	Kind    *string            `json:"kind,omitempty"`    // protocol
	Message *string            `json:"message,omitempty"` // protocol + core/soa error message
	DTO     jsondto.RawMessage `json:"dto,omitempty"`     // protocol
}

func (m *method) response(res *http.Response, outType reflect.Type, errType reflect.Type) (interface{}, error) {
	var payload bytes.Buffer

	_, err := io.Copy(&payload, res.Body)
	if err != nil {
		return nil, fmt.Errorf("protocol: read response: %w", err)
	}

	if res.Header.Get(headerRPCVer) == versionOne {
		return m.responseV1(res, payload, outType, errType)
	}

	return m.responseV0(res, payload, outType, errType)
}

func (m *method) responseV1(res *http.Response, payload bytes.Buffer, outType, errType reflect.Type) (interface{}, error) {
	switch res.Header.Get(headerRPCError) {
	case errorKindValidation:
		return nil, rpcprotocol.NewValidationError(res.Header.Get(headerRPCMessage))
	case errorKindServer:
		return nil, rpcprotocol.NewServerError(res.Header.Get(headerRPCMessage))
	case errorKindDTO:
		if errType == nil {
			return nil, fmt.Errorf("protocol: unexpected error DTO: %s", payloadErrorMessage(payload.Bytes()))
		}

		if payload.Len() == 0 {
			return nil, httpError(res, "empty response")
		}

		errDTO := reflect.New(errType).Interface()
		err := m.jsonDecoder.DecodeDTO(payload.Bytes(), errDTO)
		if err != nil {
			return nil, fmt.Errorf("protocol: decode error DTO: %w", decodeError(payload.Bytes(), err))
		}

		return nil, errDTO.(error)
	}

	if payload.Len() == 0 {
		return nil, httpError(res, "empty response")
	}

	outDTO := reflect.New(outType).Interface()
	err := m.jsonDecoder.DecodeDTO(payload.Bytes(), outDTO)
	if err != nil {
		return nil, fmt.Errorf("protocol: decode output DTO: %w", decodeError(payload.Bytes(), err))
	}

	return outDTO, nil
}

func (m *method) responseV0(res *http.Response, payload bytes.Buffer, outType, errType reflect.Type) (interface{}, error) {
	if payload.Len() == 0 {
		return nil, httpError(res, "empty response")
	}

	// response box
	var box responseBox
	err := jsondto.UnmarshalJSON(payload.Bytes(), &box)
	if err != nil {
		message := fmt.Sprintf("decode response: %q, error %v", payloadErrorMessage(payload.Bytes()), err)
		return nil, httpError(res, message)
	}

	// successful result: protocol + core/soa
	if box.Error == nil {
		if box.Result == nil {
			// result field is empty: {}
			return nil, fmt.Errorf("protocol: decode response: result field is absent")
		}

		// {"result":{..}}
		outDTO := reflect.New(outType).Interface()
		err = m.jsonDecoder.DecodeDTO(box.Result, outDTO)
		if err != nil {
			return nil, fmt.Errorf("protocol: decode output DTO: %w", decodeError(box.Result, err))
		}
		return outDTO, nil
	}

	// error handling
	var message string
	if box.Error.Message != nil {
		message = *box.Error.Message
	} else {
		message = payloadErrorMessage(payload.Bytes())
	}

	// protocol error
	if box.Error.Kind != nil {
		switch *box.Error.Kind {
		case errorKindValidation:
			// {"error":{"kind":"validation","message":".."}}
			return nil, rpcprotocol.NewValidationError(message)
		case errorKindServer:
			// {"error":{"kind":"server","message":".."}}
			return nil, rpcprotocol.NewServerError(message)
		case errorKindDTO:
			// {"error":{"kind":"dto","dto":{..}}}
			if box.Error.DTO == nil {
				return nil, fmt.Errorf("protocol: decode error DTO: empty dto field")
			}

			if errType == nil {
				return nil, fmt.Errorf(
					"protocol: unexpected error DTO: %s",
					payloadErrorMessage(box.Error.DTO),
				)
			}

			errDTO := reflect.New(errType).Interface()
			err = m.jsonDecoder.DecodeDTO(box.Error.DTO, errDTO)
			if err != nil {
				return nil, fmt.Errorf("protocol: decode error DTO: %w", decodeError(box.Error.DTO, err))
			}

			return nil, errDTO.(error)
		}
	}

	return nil, httpError(res, message)
}

func httpError(res *http.Response, message string) error {
	code := res.StatusCode

	path := "/?"
	if res.Request != nil && res.Request.URL != nil {
		path = res.Request.URL.Path
	}

	msg := fmt.Sprintf("%s %d %s", path, code, http.StatusText(code))
	if message != "" {
		msg = fmt.Sprintf("%s: %s", message, msg)
	}

	switch {
	case code == 400, code == 401, code == 403:
		return rpcprotocol.NewValidationError(msg)
	case code == 500, code == 402, code >= 404 && code != 426:
		return rpcprotocol.NewServerError(msg)
	case code >= 301 && code <= 304, code == 307, code == 308:
		return fmt.Errorf("protocol: invalid URL, redirect to %s, %s", res.Header.Get("Location"), msg)
	}

	return fmt.Errorf("protocol: %s", msg)
}

func decodeError(body []byte, err error) error {
	return fmt.Errorf("payload %q, error %w", payloadErrorMessage(body), err)
}

func payloadErrorMessage(payload []byte) string {
	index := len(payload)
	if index > payloadErrorMessageLength {
		index = payloadErrorMessageLength
	}
	return string(bytes.ToValidUTF8(payload[:index], nil))
}
