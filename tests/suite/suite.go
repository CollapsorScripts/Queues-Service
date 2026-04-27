package suite

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

const (
	host    = "http://localhost"
	port    = "8010"
	timeout = 15 * time.Second
)

type Suite struct {
	*testing.T
	BaseURL string
	Client  *http.Client
	Faker   *gofakeit.Faker
}

func New(t *testing.T) (context.Context, *Suite) {
	t.Helper()
	t.Parallel()

	ctx, cancelCtx := context.WithTimeout(context.Background(), timeout)

	t.Cleanup(func() {
		t.Helper()
		cancelCtx()
	})

	faker := gofakeit.New(0)

	return ctx, &Suite{
		T:       t,
		BaseURL: makeAddress(),
		Client:  &http.Client{Timeout: timeout},
		Faker:   faker,
	}
}

func (s *Suite) SetStandardHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
}

func makeAddress() string {
	return fmt.Sprintf("%s:%s", host, port)
}
