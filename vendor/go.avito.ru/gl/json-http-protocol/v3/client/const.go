package client

const (
	headerRPCVer        = "X-Rpc-Ver"
	headerRPCError      = "X-Rpc-Error"
	headerRPCMessage    = "X-Rpc-Message"
	headerContentType   = "Content-Type"
	headerContentLength = "Content-Length"

	versionOne = "1"
	typeJSON   = "application/json"

	errorKindValidation = "validation"
	errorKindServer     = "server"
	errorKindDTO        = "dto"

	// timing:  service.rpc.client.{destination}.{method}.{ok,invalid,error,canceled}
	// counter: service.rpc.client.{destination}.{method}.retry
	metricsKey      = "service.rpc.client.%s.%s.%s"
	metricsOk       = "ok"
	metricsInvalid  = "invalid"
	metricsError    = "error"
	metricsCanceled = "canceled"
	metricsRetry    = "retry"
	metricsEmpty    = "_"

	envServiceURL = "SERVICE_%s_URL"

	payloadErrorMessageLength = 50
)
