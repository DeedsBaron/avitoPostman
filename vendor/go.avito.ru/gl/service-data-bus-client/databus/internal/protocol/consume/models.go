package consume

type Base64String []byte

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Context struct {
	RequestID string `json:"requestID"`
	Route     string `json:"route"`
	Trace     string `json:"trace"`
	Source    string `json:"source"`
	Abc       string `json:"abc"`
	Locale    string `json:"locale"`
	Region    string `json:"region"`
}

type Message struct {
	Key       Base64String `json:"keyB64"`
	Payload   Base64String `json:"payloadB64"`
	Schema    string       `json:"schema"`
	Timestamp int64        `json:"timestamp,omitempty"`
	Context   Context      `json:"context"`
}

type Request struct {
	Client                   string
	Schema                   string   `json:"schema,omitempty"`
	Offset                   int      // -2 and 0 - oldest, -1 - latest
	BatchSize                int64    `json:"batch_size,omitempty"`
	BatchTimeout             int64    `json:"batch_timeout,omitempty"`   // in seconds
	ProcessTimeout           int64    `json:"process_timeout,omitempty"` // in seconds
	Route                    string   `json:"route,omitempty"`
	ClientSupportsAppRegions []string `json:"client_supports_app_regions,omitempty"`
	ScaleConsumers           bool     `json:"scale_consumers,omitempty"` // enables consumer scaling
}

type Response struct {
	Error *Error `json:"error,omitempty"`
}

type MessagesResponse struct {
	Messages []Message `json:"messages"`
}

type Ack struct {
	Ack int `json:"ack,omitempty"`
}
