package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestNormalize(t *testing.T) {
	cases := map[string]string{
		"go.dev":             "https://go.dev",
		"http://example.com": "http://example.com",
		"https://go.dev":     "https://go.dev",
	}
	for input, want := range cases {
		if got := normalize(input); got != want {
			t.Errorf("normalize(%q) = %q, ожидалось %q", input, got, want)
		}
	}
}

func TestReadSites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "sites.txt")
	content := "# комментарий\n\n  go.dev  \nexample.com\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	got, err := readSites(path)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"go.dev", "example.com"}
	if !slices.Equal(got, want) {
		t.Errorf("получено %v, ожидалось %v", got, want)
	}
}

func TestCheckTLS(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTeapot)
	}))
	defer server.Close()

	res := check(server.Client(), server.URL)
	if res.Err != nil {
		t.Fatal(res.Err)
	}
	if res.Status != http.StatusTeapot {
		t.Errorf("статус %d, ожидался %d", res.Status, http.StatusTeapot)
	}
	if res.CertDays <= 0 || res.CertExpiry.IsZero() {
		t.Errorf("нет данных о сертификате: %+v", res)
	}
}

func TestCheckAllKeepsOrder(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()

	urls := []string{server.URL + "/a", "http://127.0.0.1:1", server.URL + "/b"}
	results := checkAll(server.Client(), urls)

	for i, res := range results {
		if res.URL != urls[i] {
			t.Errorf("на месте %d оказался %s", i, res.URL)
		}
	}
	if results[1].Err == nil {
		t.Error("ожидалась ошибка для закрытого порта")
	}
}
