package fakes

import (
	"context"

	"github.com/google/uuid"

	"github.com/grasp-labs/ds-go-echo-middleware/v4/middleware/requestctx"
)

type Ctx struct {
	RequestID uuid.UUID
	Principal requestctx.Principal
}

func (c *Ctx) New() context.Context {
	ctx := context.Background()
	c.RequestID = uuid.New()
	c.Principal = requestctx.Principal{Kind: requestctx.KindUser, ID: "super@user.com", TenantID: uuid.New()}
	ctx = requestctx.SetRequestID(ctx, c.RequestID.String())
	ctx = requestctx.SetPrincipal(ctx, c.Principal)
	return ctx
}
