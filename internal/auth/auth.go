// Package auth decides who may call which method. Anything not listed is refused.
package auth

import (
	"context"
	"crypto/subtle"
	"slices"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/peer"
	"google.golang.org/grpc/status"
)

// Check returns nil if the caller passes.
type Check func(ctx context.Context) error

// Client admits only the named, verified client certificates.
func Client(names ...string) Check {
	return func(ctx context.Context) error {
		p, ok := peer.FromContext(ctx)
		if !ok {
			return status.Error(codes.Unauthenticated, "no peer")
		}
		t, ok := p.AuthInfo.(credentials.TLSInfo)
		if !ok || len(t.State.VerifiedChains) == 0 {
			return status.Error(codes.Unauthenticated, "no verified certificate")
		}
		if !slices.Contains(names, t.State.VerifiedChains[0][0].Subject.CommonName) {
			return status.Error(codes.PermissionDenied, "client not allowed")
		}
		return nil
	}
}

// Bearer requires "authorization: Bearer <token>". An empty token admits nobody.
// This is a shared secret, not OAuth2 or JWT verification.
func Bearer(token string) Check {
	return func(ctx context.Context) error {
		md, _ := metadata.FromIncomingContext(ctx)
		if v := md.Get("authorization"); token != "" && len(v) == 1 {
			got, ok := strings.CutPrefix(v[0], "Bearer ")
			if ok && subtle.ConstantTimeCompare([]byte(got), []byte(token)) == 1 {
				return nil
			}
		}
		return status.Error(codes.Unauthenticated, "invalid token")
	}
}

// Enforce runs every check listed for a unary method. Streaming RPCs would
// need a matching stream interceptor.
func Enforce(policy map[string][]Check) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		checks := policy[info.FullMethod]
		if len(checks) == 0 {
			return nil, status.Error(codes.PermissionDenied, "no policy for method")
		}
		for _, check := range checks {
			if err := check(ctx); err != nil {
				return nil, err
			}
		}
		return next(ctx, req)
	}
}
