package model_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"

	"financeiro-api/internal/shared/domain/model"
)

func TestCredentials_ContextAndKey(t *testing.T) {
	_, ok := model.CredentialsFrom(context.Background())
	assert.False(t, ok)
	assert.Equal(t, "", model.TenantKey(context.Background()))

	a := model.PluggyCredentials{ClientID: "id", ClientSecret: "s1", ItemIDs: []string{"i1"}}
	b := a
	b.ClientSecret = "s2"
	ctx := model.WithCredentials(context.Background(), a)
	got, ok := model.CredentialsFrom(ctx)
	assert.True(t, ok)
	assert.Equal(t, a, got)
	assert.Equal(t, a.Key(), model.TenantKey(ctx))
	assert.NotEqual(t, a.Key(), b.Key(), "secret diferente, pessoa diferente")
	assert.NotContains(t, a.Key(), "s1")
}
