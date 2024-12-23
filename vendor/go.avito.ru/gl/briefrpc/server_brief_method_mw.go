package briefrpc

import (
	"context"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

// ServerBriefMethodMW предоставляет общий тип для middleware серверных методов Brief.
//
// Пример middleware, логирующего ошибки:
//
//	func ServerLogErrorMW(log Logger) ServerBriefMethodMW {
//		return func(name string, handler func(ctx context.Context, in any, out any) error) func(ctx context.Context, in any, out any) error {
//			return func(ctx context.Context, in any, out any) error {
//				if err := handler(ctx, in, out); err != nil {
//					log.Error(log.WithError(ctx, err), "error in method", name)
//					return err
//				}
//				return nil
//			}
//		}
//	}
type ServerBriefMethodMW func(
	name string,
	handler func(ctx context.Context, in any, out any) error,
) func(ctx context.Context, in any, out any) error

// special wrapper helper

type serverMWWrapper struct {
	inner rpcprotocol.Server
	mw    ServerBriefMethodMW
}

func (s serverMWWrapper) Register(
	name string,
	inNil interface{},
	outNil interface{},
	errNil error,
	handler func(ctx context.Context, in interface{}, out interface{}) error,
) {
	h := s.mw(name, handler)
	s.inner.Register(name, inNil, outNil, errNil, h)
}
