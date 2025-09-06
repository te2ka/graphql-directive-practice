package log

import "context"

type ctxLogIDKey struct{}

func WithLogID(ctx context.Context, logID string) context.Context {
	return context.WithValue(ctx, ctxLogIDKey{}, logID)
}

func GetLogID(ctx context.Context) (string, bool) {
	logID, ok := ctx.Value(ctxLogIDKey{}).(string)
	return logID, ok
}
