package protocol

import (
	"context"
	"fmt"
	"net/http"

	"go.avito.ru/gl/service-data-bus-client/databus/internal/protocol/consume"

	"github.com/gorilla/websocket"
)

func ConsumeAuth(ctx context.Context, conn *websocket.Conn, req *consume.Request) error {
	resp := &consume.Response{}
	if err := Send(ctx, conn, req, resp); err != nil {
		return err
	}

	if resp.Error == nil {
		return nil
	}

	switch resp.Error.Code {
	case http.StatusUnauthorized:
		return fmt.Errorf("unauthorized: %q: %w", resp.Error.Message, ErrFatal)
	case http.StatusForbidden:
		return fmt.Errorf("forbidden: %q: %w", resp.Error.Message, ErrFatal)
	case http.StatusNotFound:
		return fmt.Errorf("not found: %q: %w", resp.Error.Message, ErrFatal)
	}

	return fmt.Errorf("unknown error happened while authorizing to queues: %d %s", resp.Error.Code, resp.Error.Message)
}
