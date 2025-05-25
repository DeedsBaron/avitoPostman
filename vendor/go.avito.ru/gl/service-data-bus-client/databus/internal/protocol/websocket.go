package protocol

import (
	"context"
	"fmt"
	"time"

	"github.com/gorilla/websocket"
)

func Send(ctx context.Context, conn *websocket.Conn, request interface{}, response interface{}) error {
	if err := WriteJSON(ctx, conn, request); err != nil {
		return fmt.Errorf("can not write to websocket: %w", err)
	}

	if err := ReadJSON(ctx, conn, response); err != nil {
		return fmt.Errorf("can not read from websocket: %w", err)
	}

	return nil
}

func WriteJSON(ctx context.Context, conn *websocket.Conn, data interface{}) error {
	return async(ctx, func(ctx context.Context) error {
		if err := conn.SetWriteDeadline(time.Now().Add(DefaultWebsocketWriteTimeout)); err != nil {
			return err
		}
		return conn.WriteJSON(data)
	})
}

func ReadJSON(ctx context.Context, conn *websocket.Conn, data interface{}) error {
	return async(ctx, func(ctx context.Context) error {
		if err := conn.SetReadDeadline(time.Now().Add(DefaultWebsocketReadTimeout)); err != nil {
			return err
		}
		return conn.ReadJSON(data)
	})
}

func async(ctx context.Context, f func(context.Context) error) error {
	errCh := make(chan error, 1)

	go func(errCh chan error) {
		errCh <- f(ctx)
	}(errCh)

	select {
	case <-ctx.Done():
		return ctx.Err()
	case err := <-errCh:
		return err
	}
}
