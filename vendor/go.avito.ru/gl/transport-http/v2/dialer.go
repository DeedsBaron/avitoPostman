package transport

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"net"
	"sync"
	"time"

	"github.com/rs/dnscache"
)

var (
	resetResolve       = make(chan struct{})
	initResolverOnce   sync.Once
	initResolverOnceMu sync.Mutex
	dnsCachedResolver  *dnscache.Resolver
	defaultDNSResolver dnscache.DNSResolver = net.DefaultResolver // allow to test behaviour of resolution
)

func newDialer(o *options) func(ctx context.Context, network, addr string) (net.Conn, error) {
	initResolver(o)

	dialer := &net.Dialer{
		Timeout:   o.connectionTimeout,
		KeepAlive: o.keepAliveTimeout,
	}

	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		host, port, err := net.SplitHostPort(addr)
		if err != nil {
			return nil, err
		}

		ips, err := dnsCachedResolver.LookupHost(ctx, host)
		if o.dnsResolveRetryOnTimeoutErr && isDNSTimeoutErr(err) {
			// fallback to general lookup

			lookupCtx, cancel := contextWithTimeout(ctx, o.dnsResolveRetryTimeout)
			defer cancel()

			// we set value of Resolver in initResolver func, but for safety of future changes, let's use fallback
			ips, err = dnsResolverOrDefault(dnsCachedResolver.Resolver).LookupHost(lookupCtx, host)
		}
		if err != nil {
			return nil, err
		}

		if o.onlyIPV4 {
			i := 0
			for _, ip := range ips {
				if ip4 := net.ParseIP(ip).To4(); ip4 != nil {
					ips[i] = ip
					i++
				}
			}
			ips = ips[:i]
		}

		if l := len(ips); l > 0 {
			ip := ips[rand.Intn(l)]
			return dialer.DialContext(ctx, network, net.JoinHostPort(ip, port))
		}

		return nil, fmt.Errorf("could not resolve host %q to ip address", host)
	}
}

func initResolver(o *options) {
	initResolverOnceMu.Lock()
	defer initResolverOnceMu.Unlock()

	initResolverOnce.Do(func() {
		resolver := &dnsResolverWithRetry{
			retries:       o.dnsResolveRetries,
			timeout:       o.dnsResolveRetryTimeout,
			innerResolver: defaultDNSResolver,
		}

		dnsCachedResolver = &dnscache.Resolver{
			Timeout:  o.dnsResolveTimeout,
			Resolver: resolver,
		}

		go func() {
			for {
				select {
				case <-resetResolve:
					initResolverOnceMu.Lock()
					initResolverOnce = sync.Once{}
					initResolverOnceMu.Unlock()
					return

				case <-time.After(o.dnsCacheRefreshTime):
				}

				dnsCachedResolver.RefreshWithOptions(dnscache.ResolverRefreshOptions{
					ClearUnused:      false, // do not remove records that were not used between refresh
					PersistOnFailure: true,  // if last lookup returned error, persist previous value
				})
			}
		}()
	})
}

// resetResolver is used only in tests
func resetResolver() {
	select {
	case resetResolve <- struct{}{}:
	case <-time.After(1 * time.Second):
	}
}

type dnsResolverWithRetry struct {
	retries       int
	timeout       time.Duration
	innerResolver dnscache.DNSResolver
}

func (d *dnsResolverWithRetry) LookupHost(ctx context.Context, host string) (addrs []string, err error) {
	for n := 0; n < d.retries; n++ {
		ctx, cancel := contextWithTimeout(ctx, d.timeout) //nolint:govet
		addrs, err = d.innerResolver.LookupHost(ctx, host)
		cancel()

		if isDNSTimeoutErr(err) {
			// error is dns timeout, so let's try once more time
			continue
		}

		if err != nil {
			// any other error - do not retry, just exit
			return addrs, err
		}

		return addrs, err
	}

	return addrs, err
}

func (d *dnsResolverWithRetry) LookupAddr(ctx context.Context, addr string) (names []string, err error) {
	// just a fallback
	return d.innerResolver.LookupAddr(ctx, addr)
}

func isDNSTimeoutErr(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var dnsErr *net.DNSError
	return errors.As(err, &dnsErr) && dnsErr.IsTimeout
}

func contextWithTimeout(ctx context.Context, timeout time.Duration) (context.Context, context.CancelFunc) {
	if timeout > 0 {
		return context.WithTimeout(ctx, timeout)
	}

	return ctx, func() {}
}

func dnsResolverOrDefault(resolver dnscache.DNSResolver) dnscache.DNSResolver {
	if resolver == nil {
		return defaultDNSResolver
	}

	return resolver
}
