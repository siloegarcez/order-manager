package middleware

import (
	"context"
	"crypto/tls"
	"errors"
	"io"
	"mime/multipart"
	"net/url"
	"order-manager/config"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

var errNoMultipartForm = errors.New("no multipart form")

type mockHumaContext struct {
	url    url.URL
	status int
}

func (m *mockHumaContext) Operation() *huma.Operation {
	return nil
}

func (m *mockHumaContext) Context() context.Context {
	return context.Background()
}

func (m *mockHumaContext) TLS() *tls.ConnectionState {
	return nil
}

func (m *mockHumaContext) Version() huma.ProtoVersion {
	return huma.ProtoVersion{Proto: "HTTP/1.1", ProtoMajor: 1, ProtoMinor: 1}
}

func (m *mockHumaContext) Method() string {
	return "GET"
}

func (m *mockHumaContext) Host() string {
	return "localhost"
}

func (m *mockHumaContext) RemoteAddr() string {
	return "127.0.0.1:12345"
}

func (m *mockHumaContext) URL() url.URL {
	return m.url
}

func (m *mockHumaContext) Param(name string) string {
	return ""
}

func (m *mockHumaContext) Query(name string) string {
	return ""
}

func (m *mockHumaContext) Header(name string) string {
	return ""
}

func (m *mockHumaContext) EachHeader(cb func(name, value string)) {
}

func (m *mockHumaContext) BodyReader() io.Reader {
	return nil
}

func (m *mockHumaContext) GetMultipartForm() (*multipart.Form, error) {
	return nil, errNoMultipartForm
}

func (m *mockHumaContext) SetReadDeadline(t time.Time) error {
	return nil
}

func (m *mockHumaContext) SetStatus(code int) {
	m.status = code
}

func (m *mockHumaContext) Status() int {
	return m.status
}

func (m *mockHumaContext) SetHeader(name, value string) {
}

func (m *mockHumaContext) AppendHeader(name, value string) {
}

func (m *mockHumaContext) BodyWriter() io.Writer {
	return io.Discard
}

func testConfig() config.Config {
	return config.Config{
		RabbitMQURI:                "amqp://localhost:5672/",
		MongoURI:                   "mongodb://localhost:27017",
		Port:                       8080,
		Version:                    "test-version",
		Name:                       "test",
		GracefulShutdownTimeoutSec: 10,
		ReadTimeoutSec:             15,
		WriteTimeoutSec:            15,
		IdleTimeoutSec:             60,
		DBConnMaxLifetimeSec:       0,
		DBMaxIdleConns:             10,
		DBMaxOpenConns:             10,
	}
}

func TestLoggerCallsNext(t *testing.T) {
	mw := Logger(testConfig(), nil)
	ctx := &mockHumaContext{
		url: url.URL{
			Scheme:      "",
			Opaque:      "",
			User:        nil,
			Host:        "",
			Path:        "/health",
			RawPath:     "",
			OmitHost:    false,
			ForceQuery:  false,
			RawQuery:    "",
			Fragment:    "",
			RawFragment: "",
		},
		status: 200,
	}

	called := false
	mw(ctx, func(c huma.Context) {
		called = true
		c.SetStatus(204)
	})

	if !called {
		t.Fatal("expected next middleware to be called")
	}
	if ctx.Status() != 204 {
		t.Fatalf("unexpected status: %d", ctx.Status())
	}
}

func TestRecovererCallsNextWhenNoPanic(t *testing.T) {
	mw := Recoverer(testConfig(), nil)
	ctx := &mockHumaContext{
		url: url.URL{
			Scheme:      "",
			Opaque:      "",
			User:        nil,
			Host:        "",
			Path:        "/health",
			RawPath:     "",
			OmitHost:    false,
			ForceQuery:  false,
			RawQuery:    "",
			Fragment:    "",
			RawFragment: "",
		},
		status: 200,
	}

	called := false
	mw(ctx, func(c huma.Context) {
		called = true
	})

	if !called {
		t.Fatal("expected next middleware to be called")
	}
}
