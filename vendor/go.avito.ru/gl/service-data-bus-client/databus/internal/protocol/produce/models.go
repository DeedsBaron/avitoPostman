package produce

type Base64String []byte

type Error struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type Context struct {
	RequestID string `json:"requestID"`
	Route     string `json:"route"`
	Trace     string `json:"trace"`
	Abc       string `json:"abc"`
	Locale    string `json:"locale"`
	Region    string `json:"region"`
}

type Message struct {
	Key     Base64String `json:"keyB64"`
	Payload Base64String `json:"payloadB64"`
	Context Context      `json:"context"`
}

type Request struct {
	Client                   string    `json:"client"`
	Schema                   string    `json:"schema"`
	Messages                 []Message `json:"messages"`
	ClientSupportsAppRegions []string  `json:"client_supports_app_regions,omitempty"`
}

type Response struct {
	Ack   int    `json:"ack"`
	Error *Error `json:"error,omitempty"`
}
