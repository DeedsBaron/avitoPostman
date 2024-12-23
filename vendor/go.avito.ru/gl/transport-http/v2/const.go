package transport

import (
	"time"
)

const (
	defaultAppName = "avito-http-client"
	envAppName     = "APP_NAME"

	headerXSource   = "X-Source"
	headerUserAgent = "User-Agent"

	defaultTimeout             = 1 * time.Second
	defaultConnectionTimeout   = 300 * time.Millisecond
	defaultTLSHandshakeTimeout = 1 * time.Second
	defaultKeepAliveTimeout    = 5 * time.Minute
	defaultDnsCacheRefreshTime = 10 * time.Second
	defaultDnsResolveTimeout   = 1 * time.Second
	defaultMaxIdleConnections  = 100

	defaultBreakerEnabled         = true
	defaultRequestVolumeThreshold = 20
	defaultErrorPercentThreshold  = 70
	defaultSleepWindow            = 10 * time.Second

	// WithDestinationServiceOptions()
	envErrorPercentThreshold  = "SERVICE_%s_ERROR_PERCENT_THRESHOLD"  // Breaker: Percent of errors for open circuit breaker
	envSleepWindow            = "SERVICE_%s_SLEEP_WINDOW"             // Breaker: Slip window duration
	envRequestVolumeThreshold = "SERVICE_%s_REQUEST_VOLUME_THRESHOLD" // Breaker: Request volume threshold
	envTimeout                = "SERVICE_%s_TIMEOUT"                  // Upper timeout for request
	envKeepAlive              = "SERVICE_%s_KEEP_ALIVE"               // Keep alive timeout (fallback)
	envKeepAliveTimeout       = "SERVICE_%s_KEEP_ALIVE_TIMEOUT"       // Keep alive timeout
	envConnectionTimeout      = "SERVICE_%s_CONNECTION_TIMEOUT"       // Connection timeout
	envMaxIdleConns           = "SERVICE_%s_MAX_IDLE_CONNS"           // Maximum idle keep-alive connections
	envTLSHandshakeTimeout    = "SERVICE_%s_TLS_HANDSHAKE_TIMEOUT"    // TLS handshake timeout
	envTLSClientCert          = "SERVICE_%s_TLS_CLIENT_CERT"          // TLS client certificate cert path
	envTLSClientKey           = "SERVICE_%s_TLS_CLIENT_KEY"           // TLS client certificate key

	envMethodTimeout             = "SERVICE_%s_ENDPOINT_%s_TIMEOUT"               // Upper timeout for request
	envMethodConnectionTimeout   = "SERVICE_%s_ENDPOINT_%s_CONNECTION_TIMEOUT"    // Connection timeout
	envMethodTLSHandshakeTimeout = "SERVICE_%s_ENDPOINT_%s_TLS_HANDSHAKE_TIMEOUT" // TLS handshake timeout

	// WithDestinationServiceMetrics()
	metricsBreakerOpen     = "service.http.client.breaker.open"      // metricsBreakerOpen.<destination>.<path>.<http-method>
	metricsBreakerClose    = "service.http.client.breaker.close"     // metricsBreakerOpen.<destination>.<path>.<http-method>
	metricsBreakerHalfOpen = "service.http.client.breaker.half_open" // metricsBreakerOpen.<destination>.<path>.<http-method>
)
