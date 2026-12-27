package main

import (
	"log"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func newGauge(name, help string) *prometheus.GaugeVec {
	return prometheus.NewGaugeVec(prometheus.GaugeOpts{Name: name, Help: help}, []string{"url"})
}

var (
	siteUp          = newGauge("sitewatch_up", "1, если сайт отвечает со статусом ниже 400")
	responseSeconds = newGauge("sitewatch_response_seconds", "Время ответа в секундах")
	statusCode      = newGauge("sitewatch_status_code", "HTTP-статус ответа")
	certExpiry      = newGauge("sitewatch_cert_expiry_timestamp_seconds", "Когда истекает сертификат (Unix-время)")
)

// record переносит результат проверки в метрики.
func record(res Result) {
	if res.Err != nil {
		siteUp.WithLabelValues(res.URL).Set(0)
		// старые значения убираем, чтобы не выдавать их за свежие
		responseSeconds.DeleteLabelValues(res.URL)
		statusCode.DeleteLabelValues(res.URL)
		certExpiry.DeleteLabelValues(res.URL)
		return
	}

	up := 0.0
	if res.Status < 400 {
		up = 1
	}
	siteUp.WithLabelValues(res.URL).Set(up)
	responseSeconds.WithLabelValues(res.URL).Set(res.Duration.Seconds())
	statusCode.WithLabelValues(res.URL).Set(float64(res.Status))
	if !res.CertExpiry.IsZero() {
		certExpiry.WithLabelValues(res.URL).Set(float64(res.CertExpiry.Unix()))
	}
}

// serve проверяет сайты по расписанию и отдаёт /metrics.
func serve(addr string, interval time.Duration, client *http.Client, urls []string) error {
	prometheus.MustRegister(siteUp, responseSeconds, statusCode, certExpiry)

	go func() {
		for {
			for _, res := range checkAll(client, urls) {
				record(res)
			}
			time.Sleep(interval)
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	log.Printf("метрики на %s/metrics, проверка каждые %s", addr, interval)
	return http.ListenAndServe(addr, mux)
}
