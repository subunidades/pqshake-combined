// Package random serves secure random integers.
package random

import (
	"context"
	"errors"
	"fmt"
	"log"

	pb "github.com/subunidades/pqshake-combined/api/random/v1"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// Source is where the service gets its numbers.
type Source func(ctx context.Context, n, min, max int32) ([]int32, error)

// Pick never falls back: asking for RANDOM.ORG without a key is an error.
func Pick(name, key string) (Source, error) {
	switch name {
	case "", "local":
		return Local, nil
	case "randomorg":
		if key == "" {
			return nil, errors.New("set RANDOM_ORG_API_KEY")
		}
		return newRandomOrg("https://api.random.org/json-rpc/4/invoke", key).integers, nil
	}
	return nil, fmt.Errorf("RANDOM_SOURCE must be local or randomorg, not %q", name)
}

// Service implements the Random gRPC service.
type Service struct {
	pb.UnimplementedRandomServer
	Source Source
}

// Integers validates the request and asks the source.
func (s *Service) Integers(ctx context.Context, q *pb.IntegersRequest) (*pb.IntegersReply, error) {
	if q.N < 1 || q.N > 100 || q.Min < -1e9 || q.Max > 1e9 || q.Min >= q.Max {
		return nil, status.Error(codes.InvalidArgument, "need 1<=n<=100 and -1e9<=min<max<=1e9")
	}
	data, err := s.Source(ctx, q.N, q.Min, q.Max)
	if errors.Is(err, errLimited) {
		return nil, status.Error(codes.ResourceExhausted, err.Error())
	}
	if err != nil {
		log.Printf("source: %v", err)
		return nil, status.Error(codes.Unavailable, "random source unavailable")
	}
	return &pb.IntegersReply{Data: data}, nil
}
