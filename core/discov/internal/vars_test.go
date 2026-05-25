package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

func TestSetEtcdClientLogger(t *testing.T) {
	original := EtcdClientLogger
	t.Cleanup(func() {
		EtcdClientLogger = original
	})

	logger := zap.NewExample()
	SetEtcdClientLogger(logger)
	assert.Equal(t, logger, EtcdClientLogger)

	SetEtcdClientLogger(nil)
	assert.NotNil(t, EtcdClientLogger)
}
