package context

import (
	"context"
	"sync"
)

type ctxKey string

const waitGroupKey ctxKey = "waitgroup"
const cancelFuncKey ctxKey = "cancelFunc"

func WithWaitGroup(ctx context.Context, wg *sync.WaitGroup) context.Context {
	return context.WithValue(ctx, waitGroupKey, wg)
}

func GetWaitGroup(ctx context.Context) *sync.WaitGroup {
	if wg, ok := ctx.Value(waitGroupKey).(*sync.WaitGroup); ok {
		return wg
	}

	return nil
}

func WithApplicationCancelCauseFunc(ctx context.Context, cancel *context.CancelCauseFunc) context.Context {
	return context.WithValue(ctx, cancelFuncKey, cancel)
}

func GetApplicationCancelCauseFunc(ctx context.Context) *context.CancelCauseFunc {
	if cancel, ok := ctx.Value(cancelFuncKey).(*context.CancelCauseFunc); ok {
		return cancel
	}

	return nil
}
