package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"
)

func newTestServer() (*Router, *httptest.Server) {
	r := New("127.0.0.1", 8010)
	ts := httptest.NewServer(r.mux)
	return r, ts
}

func body(t *testing.T, resp *http.Response) string {
	t.Helper()

	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

func TestPutGet(t *testing.T) {
	_, ts := newTestServer()
	defer ts.Close()

	resp, err := http.DefaultClient.Do(
		mustRequest("PUT", ts.URL+"/pet?v=cat"),
	)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}

	resp, err = http.Get(ts.URL + "/pet")
	if err != nil {
		t.Fatal(err)
	}

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("want 200, got %d", resp.StatusCode)
	}

	if got := body(t, resp); got != "cat" {
		t.Fatalf("want cat, got %q", got)
	}
}

func TestFIFO(t *testing.T) {
	_, ts := newTestServer()
	defer ts.Close()

	values := []string{"cat", "dog", "fox"}

	for _, v := range values {
		resp, err := http.DefaultClient.Do(
			mustRequest("PUT", ts.URL+"/pet?v="+v),
		)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
	}

	for _, want := range values {
		resp, err := http.Get(ts.URL + "/pet")
		if err != nil {
			t.Fatal(err)
		}

		got := body(t, resp)

		if got != want {
			t.Fatalf("want %q, got %q", want, got)
		}
	}
}

func TestEmptyQueue(t *testing.T) {
	_, ts := newTestServer()
	defer ts.Close()

	resp, err := http.Get(ts.URL + "/pet")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("want 404, got %d", resp.StatusCode)
	}
}

func TestTimeoutWaiterGetsMessage(t *testing.T) {
	_, ts := newTestServer()
	defer ts.Close()

	var wg sync.WaitGroup
	wg.Add(1)

	var got string

	go func() {
		defer wg.Done()

		resp, err := http.Get(ts.URL + "/pet?timeout=2")
		if err != nil {
			t.Error(err)
			return
		}

		if resp.StatusCode != http.StatusOK {
			t.Errorf("want 200, got %d", resp.StatusCode)
			return
		}

		got = body(t, resp)
	}()

	time.Sleep(100 * time.Millisecond)

	resp, err := http.DefaultClient.Do(
		mustRequest("PUT", ts.URL+"/pet?v=cat"),
	)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	wg.Wait()

	if got != "cat" {
		t.Fatalf("want cat, got %q", got)
	}
}

func TestWaitersFIFO(t *testing.T) {
	_, ts := newTestServer()
	defer ts.Close()

	results := make([]string, 2)
	var wg sync.WaitGroup

	wg.Add(2)

	go func() {
		defer wg.Done()

		resp, err := http.Get(ts.URL + "/pet?timeout=3")
		if err != nil {
			t.Error(err)
			return
		}

		results[0] = body(t, resp)
	}()

	time.Sleep(50 * time.Millisecond)

	go func() {
		defer wg.Done()

		resp, err := http.Get(ts.URL + "/pet?timeout=3")
		if err != nil {
			t.Error(err)
			return
		}

		results[1] = body(t, resp)
	}()

	time.Sleep(100 * time.Millisecond)

	resp, _ := http.DefaultClient.Do(
		mustRequest("PUT", ts.URL+"/pet?v=cat"),
	)
	resp.Body.Close()

	resp, _ = http.DefaultClient.Do(
		mustRequest("PUT", ts.URL+"/pet?v=dog"),
	)
	resp.Body.Close()

	wg.Wait()

	if results[0] != "cat" {
		t.Fatalf("first waiter want cat, got %q", results[0])
	}

	if results[1] != "dog" {
		t.Fatalf("second waiter want dog, got %q", results[1])
	}
}

func mustRequest(method, url string) *http.Request {
	req, err := http.NewRequest(method, url, nil)
	if err != nil {
		panic(err)
	}
	return req
}
