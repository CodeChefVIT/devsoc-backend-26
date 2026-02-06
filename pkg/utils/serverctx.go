package utils

import "context"

var (
    ServerCtx    context.Context
    ServerCancel context.CancelFunc
)

func InitServerContext() {
    ServerCtx, ServerCancel = context.WithCancel(context.Background())
}

func StopServerContext() {
    if ServerCancel != nil {
        ServerCancel()
    }
}

func ServerContext() context.Context {
    if ServerCtx == nil {
        return context.Background()
    }
    return ServerCtx
}
