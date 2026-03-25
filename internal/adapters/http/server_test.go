package http

import (
	"errors"
	stdhttp "net/http"
	"order-manager/config"
	"testing"
	"time"

	"github.com/danielgtaylor/huma/v2"
)

var errInvalidField = errors.New("field is invalid")

func testConfig() *config.Config {
	return &config.Config{
		RabbitMQURI:                "amqp://localhost:5672/",
		MongoURI:                   "mongodb://localhost:27017",
		Port:                       8081,
		Version:                    "test-v1",
		Name:                       "Order Manager Test",
		GracefulShutdownTimeoutSec: 1,
		ReadTimeoutSec:             2,
		WriteTimeoutSec:            3,
		IdleTimeoutSec:             4,
		DBConnMaxLifetimeSec:       0,
		DBMaxIdleConns:             5,
		DBMaxOpenConns:             5,
	}
}

func TestNew(t *testing.T) {
	cfg := testConfig()
	s := New(cfg)

	if s == nil {
		t.Fatal("expected server instance")
	}
	if s.httpServer == nil || s.router == nil || s.huma == nil {
		t.Fatal("expected initialized internals")
	}
	if s.httpServer.Addr != ":8081" {
		t.Fatalf("unexpected address: %s", s.httpServer.Addr)
	}
	if s.httpServer.ReadTimeout != 2*time.Second {
		t.Fatalf("unexpected read timeout: %v", s.httpServer.ReadTimeout)
	}
	if s.httpServer.WriteTimeout != 3*time.Second {
		t.Fatalf("unexpected write timeout: %v", s.httpServer.WriteTimeout)
	}
	if s.httpServer.IdleTimeout != 4*time.Second {
		t.Fatalf("unexpected idle timeout: %v", s.httpServer.IdleTimeout)
	}
}

func TestHumaNewErrorMapping(t *testing.T) {
	_ = New(testConfig())

	err500 := huma.NewError(stdhttp.StatusInternalServerError, "boom")
	model500, ok := err500.(*huma.ErrorModel)
	if !ok {
		t.Fatalf("unexpected error model type: %T", err500)
	}
	if model500.Status != stdhttp.StatusInternalServerError {
		t.Fatalf("unexpected status for 500 mapping")
	}
	if model500.Detail != stdhttp.StatusText(stdhttp.StatusInternalServerError) {
		t.Fatalf("expected sanitized 500 detail")
	}

	err400 := huma.NewError(stdhttp.StatusBadRequest, "bad request", errInvalidField)
	model400, ok := err400.(*huma.ErrorModel)
	if !ok {
		t.Fatalf("unexpected error model type: %T", err400)
	}
	if model400.Status != stdhttp.StatusBadRequest {
		t.Fatalf("unexpected status for 400 mapping")
	}
	if model400.Detail != "bad request" {
		t.Fatalf("expected explicit client detail")
	}
}

func TestListenAndServeInvalidAddr(t *testing.T) {
	s := New(testConfig())
	s.httpServer.Addr = ":-1"

	err := s.ListenAndServe()
	if err == nil {
		t.Fatal("expected listen error for invalid address")
	}
}

func TestGracefulShutdownWithoutRunningServer(t *testing.T) {
	s := New(testConfig())

	err := s.GracefulShutdown()
	if err != nil && !errors.Is(err, stdhttp.ErrServerClosed) {
		t.Fatalf("unexpected shutdown error: %v", err)
	}
}
