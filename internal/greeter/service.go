// Package greeter is the hello-world demo service.
package greeter

import (
	"context"

	pb "github.com/subunidades/pqshake-combined/api/greeter/v1"
)

// Service implements the Greeter gRPC service.
type Service struct {
	pb.UnimplementedGreeterServer
}

// SayHello greets the caller.
func (Service) SayHello(_ context.Context, req *pb.HelloRequest) (*pb.HelloReply, error) {
	return &pb.HelloReply{Message: "Hello, " + req.Name + "!"}, nil
}
