package server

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

	// timing: service.rpc.server.{{source}}.{method}.{ok,invalid,error}
	metricsPrefix  = "service.rpc.server."
	metricsSuffix  = ".%s.%s" // .{method}.{ok,invalid,error}
	metricsOk      = "ok"
	metricsInvalid = "invalid"
	metricsError   = "error"
	metricsCancel  = "cancel"
	metricsEmpty   = "_"
)
