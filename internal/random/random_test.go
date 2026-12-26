package random

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func fake(body string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, body)
	}))
}

func TestRandomOrgSource(t *testing.T) {
	f := fake(`{"result":{"random":{"data":[4,2]},"advisoryDelay":0}}`)
	defer f.Close()
	src := newRandomOrg(f.URL, "k")
	got, err := src.integers(context.Background(), 2, 1, 9)
	if err != nil || !slices.Equal(got, []int32{4, 2}) {
		t.Fatal(got, err)
	}
	if _, err := src.integers(context.Background(), 2, 1, 9); err != errLimited {
		t.Fatal("want rate limit, got", err)
	}
	if _, err := Pick("randomorg", ""); err == nil {
		t.Fatal("missing key accepted")
	}
}

func TestRandomOrgOutOfRange(t *testing.T) {
	f := fake(`{"result":{"random":{"data":[4,20]},"advisoryDelay":0}}`)
	defer f.Close()
	if _, err := newRandomOrg(f.URL, "k").integers(context.Background(), 2, 1, 9); err == nil {
		t.Fatal("out of range value accepted")
	}
}
