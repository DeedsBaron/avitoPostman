package tracewrap

import (
	"fmt"
	"io"
	"os"

	"go.avito.ru/gl/tracingapi"
	tracingcfg "go.avito.ru/gl/tracingsdk/config"
)

const (
	envAgentHost = "JAEGER_AGENT_HOST"
	envHostIP    = "HOST_IP"
)

// Init creates new Jaeger tracer and registers it as tracingapi's global tracer
func Init(opts ...Option) (io.Closer, error) {
	cfg, err := cfgFromEnv()
	if err != nil {
		return nil, fmt.Errorf("unable to parse Jaeger envs: %w", err)
	}

	tracer, closer, err := cfg.NewTracer(opts...)
	if err != nil {
		return nil, fmt.Errorf("unable to initialize Jaeger tracer: %w", err)
	}

	tracingapi.SetGlobalTracer(tracer)

	return closer, nil
}

func cfgFromEnv() (*tracingcfg.Configuration, error) {
	// Set JAEGER_AGENT_HOST as HOST_IP if former is empty
	if os.Getenv(envAgentHost) == "" {
		if hostIP := os.Getenv(envHostIP); hostIP != "" {
			os.Setenv(envAgentHost, hostIP)
		}
	}

	cfg, err := tracingcfg.FromEnv()
	if err != nil {
		return nil, err
	}

	if cfg.Reporter == nil {
		cfg.Reporter = &tracingcfg.ReporterConfig{}
	}
	cfg.Reporter.LogSpans = true

	return cfg, nil
}
