package internal

import (
	"time"

	"go.uber.org/zap"
)

const (
	// Delimiter is a separator that separates the etcd path.
	Delimiter = '/'

	autoSyncInterval   = time.Minute
	coolDownInterval   = time.Second
	dialTimeout        = 5 * time.Second
	requestTimeout     = 3 * time.Second
	endpointsSeparator = ","
)

var (
	// DialTimeout is the dial timeout.
	DialTimeout = dialTimeout
	// RequestTimeout is the request timeout.
	RequestTimeout = requestTimeout
	// EtcdClientLogger is the logger used by etcd client internals.
	// Default to NOP to avoid noisy logs in production, and let callers opt in.
	EtcdClientLogger = zap.NewNop()
	// NewClient is used to create etcd clients.
	NewClient = DialClient
)

// SetEtcdClientLogger sets the etcd client's internal logger.
// Passing nil resets it to a no-op logger.
func SetEtcdClientLogger(logger *zap.Logger) {
	if logger == nil {
		EtcdClientLogger = zap.NewNop()
		return
	}

	EtcdClientLogger = logger
}
