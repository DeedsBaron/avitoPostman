// Zstd middleware for client and server.
// Defaults are based on https://cf.avito.ru/pages/viewpage.action?pageId=148616419
package zstd

import (
	"bytes"
	"io"
	"io/ioutil"
	"net/http"
	"strconv"

	"github.com/DataDog/zstd"
)

type roundTripperFunc func(*http.Request) (*http.Response, error)

func (rt roundTripperFunc) RoundTrip(r *http.Request) (*http.Response, error) { return rt(r) }

func ClientMW(opts ...Option) func(http.RoundTripper) http.RoundTripper {
	o := newOptions(opts...)
	return func(rt http.RoundTripper) http.RoundTripper {
		state := o.strategy()
		return roundTripperFunc(func(r *http.Request) (*http.Response, error) {
			var supported bool

			if supported = state.Get(r); supported && readyToEncode(r, o.minLength) {
				if err := encode(r, o.level); err != nil {
					return nil, err
				}
			}

			r.Header.Add(headerAcceptEncoding, encodingZstd)
			res, err := rt.RoundTrip(r)
			if err != nil {
				state.Update(r, supported, false)
				return nil, err
			}

			if res.Header.Get(headerContentEncoding) != encodingZstd {
				state.Update(r, supported, false)
				return res, nil
			}

			if err = decode(res); err != nil {
				return nil, err
			}

			state.Update(r, supported, true)

			return res, nil
		})
	}
}

func readyToEncode(r *http.Request, min int64) bool {
	if len(r.TransferEncoding) != 0 || r.Header.Get(headerContentEncoding) != "" {
		return false
	}

	if r.ContentLength > 0 && r.ContentLength >= min {
		return true
	}

	cl := r.Header.Get(headerContentLength)
	if cl == "" {
		return false
	}

	if l, e := strconv.ParseInt(cl, 10, 64); e == nil && l > 0 && l >= min {
		return true
	}

	return false
}

func decode(res *http.Response) error {
	buf := bytesBufferPool.Get().(*bytes.Buffer)
	defer bytesBufferPool.Put(buf)
	buf.Reset()

	_, err := buf.ReadFrom(res.Body)
	if err != nil {
		return err
	}
	b, err := zstd.Decompress(nil, buf.Bytes())
	if err != nil {
		return err
	}
	res.Body = ioutil.NopCloser(bytes.NewReader(b))
	res.ContentLength = int64(len(b))
	res.Header.Set(headerContentLength, strconv.Itoa(len(b)))
	res.Header.Del(headerContentEncoding)

	return nil
}

func encode(req *http.Request, level int) error {
	buf := bytesBufferPool.Get().(*bytes.Buffer)
	defer bytesBufferPool.Put(buf)
	buf.Reset()

	_, err := buf.ReadFrom(req.Body)
	if err != nil {
		return err
	}
	c, err := zstd.CompressLevel(nil, buf.Bytes(), level)
	if err != nil {
		return err
	}
	req.GetBody = func() (io.ReadCloser, error) { return ioutil.NopCloser(bytes.NewReader(c)), nil }
	req.Body, _ = req.GetBody()
	req.ContentLength = int64(len(c))
	req.Header.Set(headerContentLength, strconv.Itoa(len(c)))
	req.Header.Set(headerContentEncoding, encodingZstd)

	return nil
}
