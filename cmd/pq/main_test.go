package main

import (
	"context"
	"net"
	"testing"

	greeterpb "github.com/subunidades/pqshake-combined/api/greeter/v1"
	randompb "github.com/subunidades/pqshake-combined/api/random/v1"
	"github.com/subunidades/pqshake-combined/internal/random"
	"github.com/subunidades/pqshake-combined/pqsec"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

// End to end over real TLS: the policy for both services.
func TestPolicy(t *testing.T) {
	ca, err := pqsec.NewCA("ca")
	if err != nil {
		t.Fatal(err)
	}
	srv, err := ca.IssueServer("localhost")
	if err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	s := newServer(credentials.NewTLS(pqsec.ServerConfig(srv, ca.Pool())), random.Local, []string{"alice"}, "secret")
	go s.Serve(l)
	defer s.Stop()

	for _, tc := range []struct {
		who, method, header string
		want                codes.Code
	}{
		{"alice", "random", "", codes.OK},
		{"eve", "random", "", codes.PermissionDenied},
		{"demo-client", "greet", "Bearer secret", codes.OK},
		{"demo-client", "greet", "Bearer wrong", codes.Unauthenticated},
		{"demo-client", "greet", "secret", codes.Unauthenticated},
		{"demo-client", "greet", "", codes.Unauthenticated},
		{"alice", "greet", "Bearer secret", codes.PermissionDenied},
	} {
		c, err := ca.IssueClient(tc.who)
		if err != nil {
			t.Fatal(err)
		}
		conn, err := grpc.NewClient(l.Addr().String(), grpc.WithTransportCredentials(
			credentials.NewTLS(pqsec.ClientConfig(c, ca.Pool(), "localhost"))))
		if err != nil {
			t.Fatal(err)
		}
		ctx := context.Background()
		if tc.header != "" {
			ctx = metadata.AppendToOutgoingContext(ctx, "authorization", tc.header)
		}
		if tc.method == "random" {
			_, err = randompb.NewRandomClient(conn).Integers(ctx, &randompb.IntegersRequest{N: 2, Min: 1, Max: 9})
		} else {
			_, err = greeterpb.NewGreeterClient(conn).SayHello(ctx, &greeterpb.HelloRequest{Name: "x"})
		}
		if got := status.Code(err); got != tc.want {
			t.Errorf("%s %s %q: got %v, want %v (%v)", tc.who, tc.method, tc.header, got, tc.want, err)
		}
		conn.Close()
	}
}
