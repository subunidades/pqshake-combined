// pq runs the random and greeter services over post-quantum mutual TLS.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"strings"
	"time"

	greeterpb "github.com/subunidades/pqshake-combined/api/greeter/v1"
	randompb "github.com/subunidades/pqshake-combined/api/random/v1"
	"github.com/subunidades/pqshake-combined/internal/auth"
	"github.com/subunidades/pqshake-combined/internal/greeter"
	"github.com/subunidades/pqshake-combined/internal/random"
	"github.com/subunidades/pqshake-combined/pqsec"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
	"google.golang.org/grpc/metadata"
)

const (
	dir  = "certs/"
	addr = "localhost:50051"
)

// issue creates one CA, one server certificate and one certificate per client.
func issue(dir string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	ca, err := pqsec.NewCA("pq-ca")
	if err != nil {
		return err
	}
	if err := ca.SaveCert(dir + "ca.pem"); err != nil {
		return err
	}
	srv, err := ca.IssueServer("localhost")
	if err != nil {
		return err
	}
	if err := pqsec.Save(srv, dir+"server.pem", dir+"server.key"); err != nil {
		return err
	}
	for _, name := range []string{"alice", "demo-client"} {
		c, err := ca.IssueClient(name)
		if err != nil {
			return err
		}
		if err := pqsec.Save(c, dir+name+".pem", dir+name+".key"); err != nil {
			return err
		}
	}
	return nil
}

func load(dir, name string) (tls.Certificate, *x509.CertPool, error) {
	cert, err := tls.LoadX509KeyPair(dir+name+".pem", dir+name+".key")
	if err != nil {
		return cert, nil, err
	}
	pem, err := os.ReadFile(dir + "ca.pem")
	if err != nil {
		return cert, nil, err
	}
	roots := x509.NewCertPool()
	if !roots.AppendCertsFromPEM(pem) {
		return cert, nil, errors.New("invalid CA file")
	}
	return cert, roots, nil
}

// newServer is the one place where services and access rules are wired.
func newServer(creds credentials.TransportCredentials, src random.Source, randomClients []string, token string) *grpc.Server {
	policy := map[string][]auth.Check{
		randompb.Random_Integers_FullMethodName:   {auth.Client(randomClients...)},
		greeterpb.Greeter_SayHello_FullMethodName: {auth.Client("demo-client"), auth.Bearer(token)},
	}
	s := grpc.NewServer(grpc.Creds(creds), grpc.UnaryInterceptor(auth.Enforce(policy)))
	randompb.RegisterRandomServer(s, &random.Service{Source: src})
	greeterpb.RegisterGreeterServer(s, greeter.Service{})
	return s
}

func serve() error {
	token := os.Getenv("PQ_TOKEN")
	if token == "" {
		return errors.New("set PQ_TOKEN")
	}
	src, err := random.Pick(os.Getenv("RANDOM_SOURCE"), os.Getenv("RANDOM_ORG_API_KEY"))
	if err != nil {
		return err
	}
	names := os.Getenv("ALLOWED_CLIENTS")
	if names == "" {
		names = "alice"
	}
	allowed := strings.Split(names, ",")
	for i := range allowed {
		allowed[i] = strings.TrimSpace(allowed[i])
	}
	cert, roots, err := load(dir, "server")
	if err != nil {
		return err
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Printf("listening on %s", addr)
	creds := credentials.NewTLS(pqsec.ServerConfig(cert, roots))
	return newServer(creds, src, allowed, token).Serve(l)
}

func dial(name string) (*grpc.ClientConn, error) {
	cert, roots, err := load(dir, name)
	if err != nil {
		return nil, err
	}
	return grpc.NewClient(addr, grpc.WithTransportCredentials(
		credentials.NewTLS(pqsec.ClientConfig(cert, roots, "localhost"))))
}

func callRandom(ctx context.Context) error {
	conn, err := dial("alice")
	if err != nil {
		return err
	}
	defer conn.Close()
	r, err := randompb.NewRandomClient(conn).Integers(ctx, &randompb.IntegersRequest{N: 5, Min: 1, Max: 100})
	if err != nil {
		return err
	}
	fmt.Println(r.Data)
	return nil
}

func callGreeter(ctx context.Context) error {
	conn, err := dial("demo-client")
	if err != nil {
		return err
	}
	defer conn.Close()
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", "Bearer "+os.Getenv("PQ_TOKEN"))
	r, err := greeterpb.NewGreeterClient(conn).SayHello(ctx, &greeterpb.HelloRequest{Name: "PQ"})
	if err != nil {
		return err
	}
	fmt.Println(r.Message)
	return nil
}

func run(args []string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	switch strings.Join(args, " ") {
	case "certs":
		return issue(dir)
	case "server":
		return serve()
	case "client random":
		return callRandom(ctx)
	case "client greet":
		return callGreeter(ctx)
	}
	return errors.New("usage: pq certs | server | client random | client greet")
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}
