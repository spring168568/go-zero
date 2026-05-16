package discov

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zeromicro/go-zero/core/discov/internal"
	"github.com/zeromicro/go-zero/core/stringx"
	"go.uber.org/zap"
)

func TestRegisterAccount(t *testing.T) {
	endpoints := []string{
		"localhost:2379",
	}
	user := "foo" + stringx.Rand()
	RegisterAccount(endpoints, user, "bar")
	account, ok := internal.GetAccount(endpoints)
	assert.True(t, ok)
	assert.Equal(t, user, account.User)
	assert.Equal(t, "bar", account.Pass)
}

func TestSetEtcdClientLogger(t *testing.T) {
	original := internal.EtcdClientLogger
	t.Cleanup(func() {
		internal.EtcdClientLogger = original
	})

	logger := zap.NewExample()
	SetEtcdClientLogger(logger)
	assert.Equal(t, logger, internal.EtcdClientLogger)

	SetEtcdClientLogger(nil)
	assert.NotNil(t, internal.EtcdClientLogger)
}
