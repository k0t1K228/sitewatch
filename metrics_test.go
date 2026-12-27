package main

import (
	"errors"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestRecord(t *testing.T) {
	url := "https://test.invalid"

	record(Result{URL: url, Status: 200, Duration: 2 * time.Second})
	if got := testutil.ToFloat64(siteUp.WithLabelValues(url)); got != 1 {
		t.Errorf("up = %v, ожидалось 1", got)
	}
	if got := testutil.ToFloat64(responseSeconds.WithLabelValues(url)); got != 2 {
		t.Errorf("время ответа = %v, ожидалось 2", got)
	}

	record(Result{URL: url, Err: errors.New("нет связи")})
	if got := testutil.ToFloat64(siteUp.WithLabelValues(url)); got != 0 {
		t.Errorf("up = %v, ожидалось 0", got)
	}
	if n := testutil.CollectAndCount(responseSeconds); n != 0 {
		t.Errorf("старое время ответа не удалено, серий: %d", n)
	}
}
