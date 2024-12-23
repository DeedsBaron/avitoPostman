package transport

import (
	"crypto/tls"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode"
)

type options struct {
	appName string

	destination       string // service name
	destinationMethod string // method name
	metrics           Metrics

	// transport

	timeout                     time.Duration
	connectionTimeout           time.Duration
	tlsHandshakeTimeout         time.Duration
	keepAliveTimeout            time.Duration
	dnsCacheRefreshTime         time.Duration
	dnsResolveTimeout           time.Duration
	dnsResolveRetries           int
	dnsResolveRetryTimeout      time.Duration
	dnsResolveRetryOnTimeoutErr bool
	tlsCertificate              *tls.Certificate
	maxIdleConnections          int
	onlyIPV4                    bool
	mw                          []func(http.RoundTripper) http.RoundTripper

	// circuit breaker

	breakerEnabled                bool
	breakerRequestVolumeThreshold int
	breakerErrorPercentThreshold  int
	breakerSleepWindow            time.Duration

	customMethodOptions  map[string][]MethodOption
	methodOptionsFromEnv bool
}

type Option interface {
	ApplyOption(*options)
}

type MethodOption interface {
	ApplyMethodOption(*options)
}

type CommonOption interface {
	Option
	MethodOption
}

type optionFunc func(*options)

func (f optionFunc) ApplyOption(o *options) {
	f(o)
}

type commonOptionFunc func(*options)

func (f commonOptionFunc) ApplyOption(o *options) {
	f(o)
}

func (f commonOptionFunc) ApplyMethodOption(o *options) {
	f(o)
}

type MethodOptions struct {
	method string
	opts   []MethodOption
}

func defaultOptions() options {
	name := defaultAppName
	if v := os.Getenv(envAppName); v != "" {
		name = v
	}

	return options{
		appName: name,

		timeout:                     defaultTimeout,
		connectionTimeout:           defaultConnectionTimeout,
		tlsHandshakeTimeout:         defaultTLSHandshakeTimeout,
		keepAliveTimeout:            defaultKeepAliveTimeout,
		dnsCacheRefreshTime:         defaultDnsCacheRefreshTime,
		dnsResolveTimeout:           defaultDnsResolveTimeout,
		dnsResolveRetries:           1,
		dnsResolveRetryTimeout:      defaultDnsResolveTimeout,
		dnsResolveRetryOnTimeoutErr: true,
		maxIdleConnections:          defaultMaxIdleConnections,
		tlsCertificate:              nil,
		onlyIPV4:                    false,
		mw:                          nil,

		breakerEnabled:                defaultBreakerEnabled,
		breakerRequestVolumeThreshold: defaultRequestVolumeThreshold,
		breakerErrorPercentThreshold:  defaultErrorPercentThreshold,
		breakerSleepWindow:            defaultSleepWindow,
	}
}

// WithAppName имя сервиса, где используется клиент. По умолчанию значение из переменной APP_NAME.
func WithAppName(name string) Option {
	return optionFunc(func(o *options) { o.appName = name })
}

// WithTimeout устанавливает общий timeout на все взаимодействие с сервером.
func WithTimeout(d time.Duration) CommonOption {
	return commonOptionFunc(func(o *options) { o.timeout = d })
}

// WithConnectionTimeout устанавливает timeout на установление соединения.
func WithConnectionTimeout(d time.Duration) CommonOption {
	return commonOptionFunc(func(o *options) { o.connectionTimeout = d })
}

// WithTLSHandshakeTimeout устанавливает timeout на TLS handshake.
func WithTLSHandshakeTimeout(d time.Duration) CommonOption {
	return commonOptionFunc(func(o *options) { o.tlsHandshakeTimeout = d })
}

// WithKeepAliveTimeout устанавливает timeout на keep-alive соединения.
func WithKeepAliveTimeout(d time.Duration) Option {
	return optionFunc(func(o *options) { o.keepAliveTimeout = d })
}

// WithDnsCacheRefreshTime устанавливает интервал, раз в который будет происходить инвалидация DNS cache.
// Внимание: эта опция является глобальной: она влияет на все экземпляры клиента и используется первое ее значение
func WithDnsCacheRefreshTime(d time.Duration) Option {
	return optionFunc(func(o *options) { o.dnsCacheRefreshTime = d })
}

// WithDnsResolveTimeout устанавливает общий timeout на resolve DNS имени,
// включая resolve retries, при использовании DNS cache
// По-умолчанию, равно 1 секунде.
// Внимание: эта опция является глобальной: она влияет на все экземпляры клиента и используется первое ее значение
func WithDnsResolveTimeout(d time.Duration) Option {
	return optionFunc(func(o *options) { o.dnsResolveTimeout = d })
}

// WithDnsResolveRetries устанавливает число попыток resolve DNS имени в DNS cache. По-умолчанию, 1 попытка.
// Внимание: эта опция является глобальной: она влияет на все экземпляры клиента и используется первое ее значение
func WithDnsResolveRetries(n int) Option {
	return optionFunc(func(o *options) { o.dnsResolveRetries = n })
}

// WithDnsResolveRetryTimeout устанавливает timeout каждой попытки resolve DNS имени.
// По-умолчанию, равно 1 секунде.
// Внимание: эта опция является глобальной: она влияет на все экземпляры клиента и используется первое ее значение
func WithDnsResolveRetryTimeout(d time.Duration) Option {
	return optionFunc(func(o *options) { o.dnsResolveRetryTimeout = d })
}

// WithDnsResolveRetryOnTimeoutErr определяет, надо ли пытаться однократно повторить dns resolve
// в случае ошибки resolve timeout, полученной из DNS cache. По-умолчанию, true
// Включение этой опции защищает от сохранения ошибок в DNS cache, но может приводить
// к повышенному латенси (на величину, заданную WithDnsResolveRetryTimeout) до тех пор,
// пока в кэше будет сохранена ошибка resolve (см. опцию WithDnsCacheRefreshTime)
func WithDnsResolveRetryOnTimeoutErr(v bool) Option {
	return optionFunc(func(o *options) { o.dnsResolveRetryOnTimeoutErr = v })
}

// WithMaxIdleConnections устанавливает лимит количества idle коннектов.
func WithMaxIdleConnections(n int) Option {
	return optionFunc(func(o *options) { o.maxIdleConnections = n })
}

// WithMW добавляет миддлвейр http.RoundTripper.
// Порядок миддлвейров: third(second(first(handler)))
// Последний миддлвейр будет вызван первым для всех исходящих запросов
func WithMW(wm ...func(http.RoundTripper) http.RoundTripper) Option {
	return optionFunc(func(o *options) { o.mw = append(o.mw, wm...) })
}

// WithBreakerEnabled включает и выключает circuit breaker. По умолчанию true.
func WithBreakerEnabled(enabled bool) Option {
	return optionFunc(func(o *options) { o.breakerEnabled = enabled })
}

// WithBreakerRequestVolumeThreshold определяет минимальное число запросов для оценки преодоления
// порога ErrorPercentThreshold. По умолчанию 20.
func WithBreakerRequestVolumeThreshold(n int) Option {
	return optionFunc(func(o *options) {
		if n > 0 {
			o.breakerRequestVolumeThreshold = n
		}
	})
}

// WithBreakerErrorPercentThreshold определяет количество ошибок в процентах,
// при достижении которого circuit breaker будет переведен в open состояние.
// По умолчанию 70.
func WithBreakerErrorPercentThreshold(n int) Option {
	return optionFunc(func(o *options) {
		if n > 0 && n <= 100 {
			o.breakerErrorPercentThreshold = n
		}
	})
}

// WithBreakerSleepWindow определяет время, в течение которого circuit breaker будет в состоянии open.
func WithBreakerSleepWindow(d time.Duration) Option {
	return optionFunc(func(o *options) { o.breakerSleepWindow = d })
}

// WithTLSCertificate устанавливает клиентский сертификат, используемый клиентом.
func WithTLSCertificate(cert *tls.Certificate) Option {
	return optionFunc(func(o *options) {
		o.tlsCertificate = cert
	})
}

// WithTLSCertificateFiles загружает сертификат автоматически из указанных файлов.
// Обратите внимание, что в случае ошибки (например, отсутствия указанных файлов) сертификат не будет установлен.
func WithTLSCertificateFiles(certFile, keyFile string) Option {
	return optionFunc(func(o *options) {
		if cert, err := tls.LoadX509KeyPair(certFile, keyFile); err == nil {
			WithTLSCertificate(&cert).ApplyOption(o)
		}
	})
}

// WithDestinationServiceMetrics enables metrics for destination service.
// Using WithDestinationServiceOptions() is required.
func WithDestinationServiceMetrics(m Metrics) Option {
	return optionFunc(func(o *options) { o.metrics = m })
}

// WithOnlyIPV4 фильтрует dns resolve, оставляя только ipv4 адреса
func WithOnlyIPV4(v bool) Option {
	return optionFunc(func(o *options) { o.onlyIPV4 = v })
}

// WithDestinationServiceOptions sets options for destination service from environment variables.
//
//	SERVICE_{DESTINATION}_ERROR_PERCENT_THRESHOLD (circuit breaker).
//	SERVICE_{DESTINATION}_SLEEP_WINDOW (circuit breaker).
//	SERVICE_{DESTINATION}_TIMEOUT
//	SERVICE_{DESTINATION}_KEEP_ALIVE
//	SERVICE_{DESTINATION}_CONNECTION_TIMEOUT
//	SERVICE_{DESTINATION}_TLS_HANDSHAKE_TIMEOUT
//	SERVICE_{DESTINATION}_MAX_IDLE_CONNS
//	SERVICE_{DESTINATION}_REQUEST_VOLUME_THRESHOLD
//	SERVICE_{DESTINATION}_TLS_CLIENT_CERT
//	SERVICE_{DESTINATION}_TLS_CLIENT_KEY
func WithDestinationServiceOptions(destination string, methodOpts ...MethodOptions) Option {
	dst := strings.ToUpper(strings.Replace(destination, "-", "_", -1))

	integer := func(format string, fn func(int) Option, o *options) {
		if i, err := strconv.Atoi(os.Getenv(fmt.Sprintf(format, dst))); err == nil {
			fn(i).ApplyOption(o)
		}
	}

	duration := func(format string, fn func(time.Duration) Option, o *options) {
		if d, err := time.ParseDuration(os.Getenv(fmt.Sprintf(format, dst))); err == nil {
			fn(d).ApplyOption(o)
		}
	}

	durationCommon := func(format string, fn func(time.Duration) CommonOption, o *options) {
		if d, err := time.ParseDuration(os.Getenv(fmt.Sprintf(format, dst))); err == nil {
			fn(d).ApplyOption(o)
		}
	}

	tlsCertificate := func(certFormat, keyFormat string, fn func(string, string) Option, o *options) {
		certFile, keyFile := os.Getenv(fmt.Sprintf(certFormat, dst)), os.Getenv(fmt.Sprintf(keyFormat, dst))
		if certFile != "" && keyFile != "" {
			fn(certFile, keyFile).ApplyOption(o)
		}
	}

	return optionFunc(func(o *options) {
		o.destination = destination
		o.methodOptionsFromEnv = true

		// breaker
		integer(envErrorPercentThreshold, WithBreakerErrorPercentThreshold, o)
		integer(envRequestVolumeThreshold, WithBreakerRequestVolumeThreshold, o)
		duration(envSleepWindow, WithBreakerSleepWindow, o)

		// transport
		durationCommon(envTimeout, WithTimeout, o)
		duration(envKeepAlive, WithKeepAliveTimeout, o)
		duration(envKeepAliveTimeout, WithKeepAliveTimeout, o)
		durationCommon(envConnectionTimeout, WithConnectionTimeout, o)
		durationCommon(envTLSHandshakeTimeout, WithTLSHandshakeTimeout, o)
		integer(envMaxIdleConns, WithMaxIdleConnections, o)
		tlsCertificate(envTLSClientCert, envTLSClientKey, WithTLSCertificateFiles, o)

		for _, op := range methodOpts {
			if op.method == "" {
				continue
			}

			if o.customMethodOptions == nil {
				o.customMethodOptions = make(map[string][]MethodOption)
			}
			o.customMethodOptions[op.method] = op.opts
		}
	})
}

func enrichMethodOptionsFromEnv(destination, method string, o *options) {
	dst := strings.ToUpper(strings.Replace(destination, "-", "_", -1))
	meth := camelToSnake(method)

	duration := func(format string, fn func(time.Duration) CommonOption, o *options) {
		envName := fmt.Sprintf(format, dst, meth)
		if d, err := time.ParseDuration(os.Getenv(envName)); err == nil {
			fn(d).ApplyMethodOption(o)
		}
	}

	duration(envMethodTimeout, WithTimeout, o)
	duration(envMethodConnectionTimeout, WithConnectionTimeout, o)
	duration(envMethodTLSHandshakeTimeout, WithTLSHandshakeTimeout, o)
}

// WithMethodOptions generates MethodOption struct to use inside WithDestinationServiceOptions
// for defining timeouts per method
func WithMethodOptions(methodName string, opts ...MethodOption) MethodOptions {
	return MethodOptions{method: methodName, opts: opts}
}

func camelToSnake(method string) string {
	runes := []rune(method)
	var res = make([]rune, 0, len(runes))
	for i := range runes {
		if i > 0 && unicode.IsUpper(runes[i]) &&
			(i > 0 && unicode.IsLower(runes[i-1]) || i < len(runes)-1 && unicode.IsLower(runes[i+1])) {
			res = append(res, '_')
		}
		res = append(res, unicode.ToUpper(runes[i]))
	}

	return string(res)
}
