package server

import (
	"context"
)

// RunOptions holds a set of configurations for Server.Run().
type RunOptions struct {
	gracefullCtx context.Context
	onListen     func(urls []string)
}

// RunOption is an option of Server.Run().
type RunOption func(*RunOptions)

// WithGracefullContext accepts a context to shutdown a Server
// with care for existing client connections.
func WithGracefullContext(ctx context.Context) RunOption {
	return func(options *RunOptions) {
		options.gracefullCtx = ctx
	}
}

// WithOnListen registers a callback that receives the URLs the server actually
// bound to, once every listener is accepting connections. It exists so callers
// can learn the port chosen by `--port 0` and open the right URL, which the
// server otherwise only prints to the log.
func WithOnListen(fn func(urls []string)) RunOption {
	return func(options *RunOptions) {
		options.onListen = fn
	}
}
