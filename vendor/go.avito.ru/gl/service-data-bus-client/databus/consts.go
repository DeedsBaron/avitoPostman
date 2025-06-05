package databus

import "time"

const (
	envServiceDataBusURL  = "SERVICE_DATA_BUS_URL"
	envAppName            = "APP_NAME"
	envDataBusClientID    = "SERVICE_DATA_BUS_CLIENT_ID"
	envDataBusRoute       = "SERVICE_DATA_BUS_ROUTE"
	envTLSClientCert      = "SERVICE_DATA_BUS_TLS_CLIENT_CERT" // TLS client certificate cert path
	envTLSClientKey       = "SERVICE_DATA_BUS_TLS_CLIENT_KEY"  // TLS client certificate key
	envSupportsAppRegions = "SUPPORTS_APP_REGIONS"

	headerXSource = "X-Source"

	defaultSendBatchSize    = 2
	maxSendBatchSize        = 256
	sendAttempts            = 3
	defaultSendConnections  = 2
	maxSendConnections      = 5
	defaultReceiveBatchSize = 1
	defaultHandshakeTimeout = 1 * time.Second

	metricsPrefix = "data-bus-client"
)

// public consts

const (
	OffsetNewest = -1
	OffsetOldest = -2
)
