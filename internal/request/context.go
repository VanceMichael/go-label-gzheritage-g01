package request

import "context"

type key int

const (
	userKey key = iota
	requestIDKey
)

func WithUser(ctx context.Context, user any) context.Context {
	return context.WithValue(ctx, userKey, user)
}
func User(ctx context.Context) (any, bool) { v := ctx.Value(userKey); return v, v != nil }
func WithID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}
func ID(ctx context.Context) string { v, _ := ctx.Value(requestIDKey).(string); return v }
