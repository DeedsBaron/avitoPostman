package briefrpc

type Option interface {
	ClientOption
	ServerOption
}

// WithObserver задает экземпляр observability.Observer, используемый в клиенте или сервере
func WithObserver(v Observer) Option {
	return option{
		clientOptionFunc: func(o *clientOptions) { o.observer = v },
		serverOptionFunc: func(o *serverOptions) { o.observer = v },
	}
}

// WithMetrics задает экземпляр metrics.Metrics, используемый в клиенте или сервере
func WithMetrics(v Metrics) Option {
	return option{
		clientOptionFunc: func(o *clientOptions) { o.metrics = v },
		serverOptionFunc: func(o *serverOptions) { o.metrics = v },
	}
}

// helper types

type option struct {
	clientOptionFunc
	serverOptionFunc
}

type clientOptionFunc func(*clientOptions)

func (c clientOptionFunc) client(o *clientOptions) {
	c(o)
}

type serverOptionFunc func(*serverOptions)

func (s serverOptionFunc) server(o *serverOptions) {
	s(o)
}
