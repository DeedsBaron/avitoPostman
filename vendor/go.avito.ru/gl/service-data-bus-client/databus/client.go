package databus

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
	"golang.org/x/sys/unix"

	jsondto "go.avito.ru/gl/json-dto/v2"

	"go.avito.ru/gl/service-data-bus-client/databus/internal/protocol"
	"go.avito.ru/gl/service-data-bus-client/databus/internal/protocol/consume"
	"go.avito.ru/gl/service-data-bus-client/databus/internal/protocol/produce"
	"go.avito.ru/gl/service-data-bus-client/internal"
	"go.avito.ru/gl/service-data-bus-client/internal/tracer"
)

type Client struct {
	options

	sendChs internal.TypedSyncMap[string, chan *sendReq]

	closeCh   chan struct{}
	closeWg   internal.ProtectedWaitGroup
	closeOnce sync.Once
}

type (
	messageKey interface {
		MessageKey() []byte
	}

	setMessageKey interface {
		SetMessageKey(key []byte)
	}

	sendReq struct {
		ctx        context.Context
		messages   []interface{}
		callbackCh chan error
	}
)

// New creates Data Bus client. Created Client instance must be used
// as an underling client for project specific generated client.
//
// Note: default offset WAS changed in this version of client compared
// to the previous version located in the main package.
// Do not forget to set correct offset using WithOffset method option.
//
// Please read
// http://stash.msk.avito.ru/projects/GL/repos/service-data-bus-client/browse/UPGRADE.md
// for details
func New(opts ...Option) (*Client, error) {
	options := options{}

	WithDefaultOptions()(&options)
	for _, opt := range opts {
		opt(&options)
	}

	if err := options.normalize(); err != nil {
		return nil, err
	}

	return &Client{
		options: options,
		closeCh: make(chan struct{}),
	}, nil
}

func (c *Client) Produce(ctx context.Context, schema string, messages []interface{}) (result error) {
	if len(messages) == 0 {
		return nil
	}

	sendStart := time.Now()
	defer func() {
		metricProduceTime(c, schema, time.Since(sendStart))
		metricProduceTimePerMessage(c, schema, time.Since(sendStart)/time.Duration(len(messages)))
		metricProduceResult(c, schema, result == nil)
		metricProduceLen(c, schema, len(messages))
	}()

	return tracer.TraceSending(ctx, c.observer, schema, tracer.SystemDataBus, c.clientID, func(ctx context.Context) error {
		callbackCh := make(chan error, 1)

		if err := c.send(schema, &sendReq{
			ctx:        ctx,
			messages:   messages,
			callbackCh: callbackCh,
		}); err != nil {
			return fmt.Errorf("can not produce message to internal channel for sending: %w", err)
		}

		select {
		case <-c.closeCh:
			return fmt.Errorf("waiting of messages producing result is interrupted: %w", ErrClientClosed)
		case <-ctx.Done():
			return fmt.Errorf("waiting of messages producing result is interrupted: %w", ctx.Err())
		case err := <-callbackCh:
			return err
		}
	})
}

func (c *Client) Consume(ctx context.Context, schema string, messageDTO interface{}, handler func(messages []interface{}, metas []interface{}) (int, error)) error {
	if handler == nil {
		return errors.New("nil handler passed to method Consume of queues client")
	}

	dtoType := reflect.TypeOf(messageDTO)
	if dtoType == nil {
		return errors.New("messageDTO parameter of method Consume is nil. Model reference must be passed")
	}
	dtoType = dtoType.Elem()

	handler = c.wrapHandlerInRecover(handler)

	url := protocol.ConsumeEndpoint(c.url)

	return c.doInConnect(ctx, url, func(conn *websocket.Conn, reconnect func() (*websocket.Conn, error)) error {
		select {
		case <-c.closeCh:
			return fmt.Errorf("subscribing is interrupted: %w", ErrClientClosed)
		case <-ctx.Done():
			return fmt.Errorf("subscribing is interrupted: %w", ctx.Err())
		default:
		}

		conReq := &consume.Request{
			Client:                   c.clientID,
			Schema:                   schema,
			Offset:                   c.receiveInitialOffset,
			BatchSize:                c.receiveBatchSize,
			BatchTimeout:             int64(c.receiveBatchTimeout / time.Second),
			ProcessTimeout:           int64(c.receiveProcessTimeout / time.Second),
			Route:                    c.route,
			ClientSupportsAppRegions: c.supportsAppRegions,
		}

		consumeAuthStarted := time.Now()
		err := protocol.ConsumeAuth(ctx, conn, conReq)
		metricConsumeConnectTime(c, schema, time.Since(consumeAuthStarted))
		if err != nil && errors.Is(err, protocol.ErrFatal) {
			return fmt.Errorf("consume auth failed: %w", err) // do not reconnect
		}
		if err != nil {
			return nil // reconnect
		}

	receiveLoop:
		for {
			select {
			case <-c.closeCh:
				return fmt.Errorf("subscription interrupted: %w", ErrClientClosed)
			case <-ctx.Done():
				return fmt.Errorf("subscription interrupted: %w", ctx.Err())
			default:
			}

			messages := &consume.MessagesResponse{}
			if err := protocol.ReadJSON(ctx, conn, messages); err != nil {
				return nil // reconnect
			}

			if len(messages.Messages) == 0 {
				// keep alive, just send ack back
				acksResponse := &consume.Ack{
					Ack: 0,
				}
				if err := protocol.WriteJSON(ctx, conn, acksResponse); err != nil {
					return nil // reconnect
				}
				continue receiveLoop
			}

			batchProcessingStarted := time.Now()
			metricConsumeBatchLen(c, schema, len(messages.Messages))

			objects := make([]interface{}, len(messages.Messages))
			metas := make([]interface{}, len(messages.Messages))
			finishSpans := make(finishSpans, len(messages.Messages))
			for i := range messages.Messages {
				obj, meta, finishSpan := c.fillMessageModel(ctx, reflect.New(dtoType), &messages.Messages[i], schema)
				objects[i], metas[i], finishSpans[i] = obj, meta, finishSpan
			}

			batchHandlingStarted := time.Now()
			acks, err := handler(objects, metas)
			metricConsumeBatchTime(c, schema, time.Since(batchHandlingStarted))
			if err != nil {
				{
					metricConsumeBatchError(c, schema)
					metricConsumeBatchProcessingTime(c, schema, time.Since(batchProcessingStarted))
				}
				finishSpans.finish(0)
				return err // do not reconnect in case of error from handler
			}

			acksResponse := &consume.Ack{
				Ack: acks,
			}
			ackSendStarted := time.Now()
			if err := protocol.WriteJSON(ctx, conn, acksResponse); err != nil {
				{
					metricConsumeAckTime(c, schema, time.Since(ackSendStarted))
					metricConsumeBatchProcessingTime(c, schema, time.Since(batchProcessingStarted))
				}
				finishSpans.finish(0)
				return nil // reconnect
			}
			{
				metricConsumeBatchAcks(c, schema, acks)
				metricConsumeAckTime(c, schema, time.Since(ackSendStarted))
				metricConsumeBatchProcessingTime(c, schema, time.Since(batchProcessingStarted))
			}
			finishSpans.finish(acks)
		}
	})
}

func (c *Client) Close() {
	c.closeOnce.Do(func() {
		close(c.closeCh)

		c.closeWg.Wait()
	})
}

func (c *Client) sender(schema string, sendCh chan *sendReq) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	url := protocol.ProduceEndpoint(c.url)

	respond := func(channels []chan error, respondErr error) {
		respondingStartedAt := time.Now()
		for i := range channels {
			channels[i] <- respondErr
		}
		metricProduceRespondingTime(c, schema, time.Since(respondingStartedAt))
	}

	responses := make([]chan error, 0, cap(sendCh))
	messages := make([]produce.Message, 0, c.options.sendBatchSize)

	_ = c.doInConnect(ctx, url, func(conn *websocket.Conn, reconnect func() (*websocket.Conn, error)) error {
		for {
			responses = responses[:0]
			messages = messages[:0]

			var msgsChunk *sendReq

			batchFillStarted := time.Now()

		fillBatchLoop:
			for {
				select {
				case <-c.closeCh:
					// closing client
					return ErrClientClosed
				case msgsChunk = <-sendCh:
					// got message
				default:
					// sendCh is empty
					if len(messages) > 0 {
						// we have something to send? do it
						break fillBatchLoop
					} else {
						// we do not have anything to send
						// wait for the first message
						select {
						case <-c.closeCh:
							return ErrClientClosed
						case msgsChunk = <-sendCh:
							// got message
						}
					}
				}

				if len(messages) > 0 {
					// account only second call of produce method, since we do not control when first message will be sent
					batchFillStarted = time.Now()
				}

				{
					// добавляем все сообщения, которые пришли в одном чанке
					for i := range msgsChunk.messages {
						if rawMessage, ok := msgsChunk.messages[i].(RawMessage); ok {
							messages = append(messages, rawMessage.toPublishMessage())
							continue
						}
						if rawMessage, ok := msgsChunk.messages[i].(*RawMessage); ok {
							messages = append(messages, rawMessage.toPublishMessage())
							continue
						}

						var key []byte
						if keyed, ok := msgsChunk.messages[i].(messageKey); ok {
							key = keyed.MessageKey()
						}

						payload, err := jsondto.EncodeDTO(msgsChunk.messages[i])
						if err != nil {
							msgsChunk.callbackCh <- err
							continue fillBatchLoop
						}

						newMessage := produce.Message{
							Key:     key,
							Payload: payload,
							Context: FromContext(msgsChunk.ctx, c.observer),
						}

						messages = append(messages, newMessage)
					}
					responses = append(responses, msgsChunk.callbackCh)
				}

				if int64(len(messages)) >= c.options.sendBatchSize {
					// messagePool exceeds maximum - send it
					break fillBatchLoop
				}
			}

			metricProduceBatchFillTime(c, schema, time.Since(batchFillStarted))
			metricProduceBatchLen(c, schema, len(messages))

			batchSendStarted := time.Now()

			// sending
			{
				req := produce.Request{
					Client:                   c.clientID,
					Schema:                   schema,
					Messages:                 messages,
					ClientSupportsAppRegions: c.supportsAppRegions,
				}
				resp := produce.Response{}

				var sendErr error
				for attempt := 0; attempt < sendAttempts; attempt++ {
					if sendErr = protocol.Send(ctx, conn, &req, &resp); sendErr != nil {
						if canReconnectAfterError(sendErr) {
							var err error
							conn, err = reconnect()
							if err != nil {
								metricProduceBatchSendingTime(c, schema, time.Since(batchSendStarted))
								respond(responses, fmt.Errorf("can not send message (%v) and reconnect (%v)", sendErr, err))
								return fmt.Errorf("can not create connect: %w", sendErr)
							}
							continue
						}
						metricProduceBatchSendingTime(c, schema, time.Since(batchSendStarted))
						respond(responses, sendErr)
						return nil // reconnect
					}
					break
				}
				if sendErr != nil {
					metricProduceBatchSendingTime(c, schema, time.Since(batchSendStarted))
					respond(responses, sendErr)
					return fmt.Errorf("send error: %w", sendErr)
				}

				if resp.Error != nil {
					metricProduceBatchSendingTime(c, schema, time.Since(batchSendStarted))
					respond(responses, fmt.Errorf("can not publish messages with error %w: %d %s", ErrDataBusError, resp.Error.Code, resp.Error.Message))
					return nil // reconnect
				}

				metricProduceBatchSendingTime(c, schema, time.Since(batchSendStarted))
				// Success
				respond(responses, nil)
			}
		}
	})
}

func (c *Client) fillMessageModel(ctx context.Context, prototype reflect.Value, message *consume.Message, topic string) (interface{}, *Meta, tracer.FinishSpan) {
	model := prototype.Interface()

	messageCtx := WithContext(ctx, message, c.observer)
	messageCtx, finish := tracer.WithConsumingSpan(messageCtx, c.observer, topic, tracer.SystemDataBus, c.clientID)

	meta := &Meta{
		context:   messageCtx,
		timestamp: time.Unix(message.Timestamp/1000, 0), // Timestamp is in milliseconds
		payload:   message.Payload,
		key:       message.Key,
		source:    message.Context.Source,
		schema:    topic,
	}

	if err := jsondto.DecodeDTO(message.Payload, model); err != nil {
		meta.unmarshalErr = err // user can check error of unmarshalling in case of failed message format
		return nil, meta, finish
	}

	if setKey, ok := model.(setMessageKey); ok && setKey != nil {
		setKey.SetMessageKey(message.Key)
	}

	return model, meta, finish
}

func (c *Client) send(schema string, req *sendReq) error {
	ch, loaded := c.sendChs.Load(schema)
	if !loaded {
		ch, loaded = c.sendChs.LoadOrStore(schema, make(chan *sendReq, c.options.sendBatchSize*2))
	}

	if !loaded {
		workersLeft := int64(0)

		metricProduceConnections(c, schema, int(c.options.sendConnections))
		for i := int64(0); i < c.options.sendConnections; i++ {
			c.closeWg.Add(1)
			atomic.AddInt64(&workersLeft, 1)
			go func() {
				defer c.closeWg.Done()
				defer func() {
					if atomic.AddInt64(&workersLeft, -1) == 0 {
						c.sendChs.Delete(schema)

						// cleanup channel
						for {
							select {
							case msg := <-ch:
								msg.callbackCh <- fmt.Errorf("can not send message: %w", ErrClientClosed)
							default:
								return
							}
						}
					}
				}()

				c.sender(schema, ch)
			}()
		}
	}

	metricProduceChannelLen(c, schema, len(ch)+1)
	select {
	case ch <- req:
		return nil
	case <-c.closeCh:
		return ErrClientClosed
	case <-req.ctx.Done():
		return req.ctx.Err()
	}
}

func (c *Client) doInConnect(ctx context.Context, url string, onConnect func(conn *websocket.Conn, reconnect func() (*websocket.Conn, error)) error) error {
	for {
		conn, err := c.connect(ctx, url)
		if err != nil {
			return err
		}

		err = onConnect(conn, func() (*websocket.Conn, error) {
			if conn != nil {
				_ = conn.Close() // nolint: gosec, errcheck
			}
			conn, err = c.connect(ctx, url)
			return conn, err
		})
		// conn can be nil if last connect finished with an error
		if conn != nil {
			_ = conn.Close() // nolint: gosec, errcheck
		}

		if err != nil {
			return err
		}
	}
}

func (c *Client) connect(ctx context.Context, url string) (*websocket.Conn, error) {
	select {
	case <-c.closeCh:
		return nil, fmt.Errorf("impossible to connect: %w", ErrClientClosed)
	case <-ctx.Done():
		return nil, fmt.Errorf("impossible to connect: %w", ctx.Err())
	default:
	}

	var (
		conn *websocket.Conn
		err  error
	)

	headers := http.Header{}
	if c.source != "" {
		headers.Add(headerXSource, c.source)
	}

	connectStarted := time.Now()
	defer func() {
		metricConnectTime(c, time.Since(connectStarted))
	}()

	dialer := &websocket.Dialer{
		Proxy:            http.ProxyFromEnvironment,
		HandshakeTimeout: c.options.handshakeTimeout,
		TLSClientConfig:  createTLSConfig(&c.options),
	}

	for attempt := uint(0); ; attempt++ {
		conn, _, err = dialer.Dial(url, headers)
		if err == nil {
			break
		}

		select {
		case <-c.closeCh:
			return nil, fmt.Errorf("impossible to connect: %w", ErrClientClosed)
		case <-ctx.Done():
			return nil, fmt.Errorf("impossible to connect: %w", ctx.Err())
		case <-time.After(c.reconnectDelay(attempt)):
		}
	}
	return conn, nil
}

func (c *Client) wrapHandlerInRecover(h func(messages []any, metas []any) (int, error)) func(messages []any, metas []any) (int, error) {
	if c.receiveOnPanicFunc == nil {
		return h
	}

	return func(messages []any, metas []any) (acks int, err error) {
		defer func() {
			if panicErr := recover(); panicErr != nil {
				castedErr := fmt.Errorf("%v: %s", panicErr, string(debug.Stack()))
				acks, err = c.receiveOnPanicFunc(messages, metas, castedErr)
			}
		}()

		return h(messages, metas)
	}
}

type finishSpans []tracer.FinishSpan

func (m finishSpans) finish(acks int) {
	for i := range m {
		if i < acks {
			m[i](tracer.ConsumingStatusAck)
		} else {
			m[i](tracer.ConsumingStatusNack)
		}
	}
}

func createTLSConfig(o *options) *tls.Config {
	if o.tlsCertificate == nil {
		return nil
	}

	return &tls.Config{
		Certificates: []tls.Certificate{*o.tlsCertificate},
	}
}

// canReconnectAfterError returns true if given error is not fatal, and we can try to reconnect
func canReconnectAfterError(err error) bool {
	closeErr := &websocket.CloseError{}
	return errors.Is(err, unix.EPIPE) ||
		errors.As(err, &closeErr) ||
		strings.Contains(err.Error(), "broken pipe")
}
