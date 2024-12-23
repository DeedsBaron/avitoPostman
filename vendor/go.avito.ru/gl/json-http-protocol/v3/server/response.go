package server

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"strconv"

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

var (
	errorKindServerValue     = errorKindServer
	errorKindValidationValue = errorKindValidation
	errorKindDTOValue        = errorKindDTO

	messageEncodeDTO      = "encode DTO"
	messageEncodeErrorDTO = "encode error DTO"
)

func (h *handler) response(res http.ResponseWriter, req *http.Request, out interface{}, err error) {
	if req.Header.Get(headerRPCVer) == versionOne {
		h.responseV1(req.Context(), res, out, err)
		return
	}

	h.responseV0(req.Context(), res, out, err)
}

func (h *handler) responseV1(ctx context.Context, res http.ResponseWriter, outDTO interface{}, errDTO error) {
	res.Header().Set(headerRPCVer, versionOne)

	// ok
	if errDTO == nil {
		payload, err := jsondto.EncodeDTO(outDTO)
		if err != nil {
			res.Header().Set(headerRPCError, errorKindServer)
			res.Header().Set(headerRPCMessage, messageEncodeDTO)
			res.WriteHeader(http.StatusInternalServerError)
			h.errorCallbackFn(
				ctx,
				fmt.Errorf("marshal outDTO handler error: %w", err),
			)
			return
		}

		res.Header().Set(headerContentType, typeJSON)
		res.Header().Set(headerContentLength, strconv.Itoa(len(payload)))
		res.WriteHeader(http.StatusOK)
		_, _ = res.Write(payload)
		return
	}

	// validation
	if _, ok := errDTO.(*rpcprotocol.ValidationError); ok {
		res.Header().Set(headerRPCError, errorKindValidation)
		res.Header().Set(headerRPCMessage, errDTO.Error())
		res.WriteHeader(http.StatusBadRequest)
		return
	}

	typ := reflect.TypeOf(errDTO)
	// for error implementations with pointer receiver
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	// error DTO
	if typ == h.errType {
		payload, err := jsondto.EncodeDTO(errDTO)
		if err != nil {
			res.Header().Set(headerRPCError, errorKindServer)
			res.Header().Set(headerRPCMessage, messageEncodeErrorDTO)
			res.WriteHeader(http.StatusInternalServerError)
			h.errorCallbackFn(
				ctx,
				fmt.Errorf("marshal errDTO handler error: %w", err),
			)
			return
		}

		res.Header().Set(headerRPCError, errorKindDTO)
		res.Header().Set(headerContentType, typeJSON)
		res.Header().Set(headerContentLength, strconv.Itoa(len(payload)))
		res.WriteHeader(http.StatusInternalServerError)
		_, _ = res.Write(payload)
		return
	}

	// any other error
	res.Header().Set(headerRPCError, errorKindServer)
	res.Header().Set(headerRPCMessage, errDTO.Error())
	res.WriteHeader(http.StatusInternalServerError)
}

func (h *handler) responseV0(ctx context.Context, res http.ResponseWriter, outDTO interface{}, errDTO error) {
	var err error
	var box responseBox
	var statusCode = http.StatusOK

	if errDTO == nil {
		// ok
		box.Result, err = jsondto.EncodeDTO(outDTO)
		if err != nil {
			statusCode = http.StatusInternalServerError
			box.Result = nil
			box.Error = &responseBoxError{
				Kind:    &errorKindServerValue,
				Message: &messageEncodeDTO,
			}
			h.errorCallbackFn(
				ctx,
				fmt.Errorf("marshal outDTO handler error: %w", err),
			)
		}

	} else if _, ok := errDTO.(*rpcprotocol.ValidationError); ok {
		// validation
		statusCode = http.StatusBadRequest
		message := errDTO.Error()
		box.Error = &responseBoxError{
			Kind:    &errorKindValidationValue,
			Message: &message,
		}

	} else {
		statusCode = http.StatusInternalServerError

		typ := reflect.TypeOf(errDTO)
		// for error implementations with pointer receiver
		if typ.Kind() == reflect.Ptr {
			typ = typ.Elem()
		}

		// error DTO
		if typ == h.errType {
			box.Error = &responseBoxError{
				Kind: &errorKindDTOValue,
			}
			box.Error.DTO, err = jsondto.EncodeDTO(errDTO)
			if err != nil {
				box.Error.Message = &messageEncodeErrorDTO
				box.Error.DTO = nil
			}

		} else {
			// any other error
			message := errDTO.Error()
			box.Error = &responseBoxError{
				Kind:    &errorKindServerValue,
				Message: &message,
			}
		}
	}

	payload, err := jsondto.MarshalJSON(box)
	if err != nil {
		res.WriteHeader(http.StatusInternalServerError)
		_, _ = res.Write([]byte(err.Error()))
		h.errorCallbackFn(
			ctx,
			fmt.Errorf("marshal response handler error: %w", err),
		)
	}

	res.Header().Set(headerContentType, typeJSON)
	res.WriteHeader(statusCode)
	_, _ = res.Write(payload)
}
