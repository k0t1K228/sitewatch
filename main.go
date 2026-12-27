package main

import (
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

// Result описывает итог одной проверки (похоже на dataclass в Python).
type Result struct {
	Status   int
	Duration time.Duration
	CertDays int // -1, если сайт без TLS
}

func check(client *http.Client, url string) (Result, error) {
	start := time.Now()

	resp, err := client.Get(url)
	if err != nil {
		return Result{}, err
	}
	defer resp.Body.Close()

	res := Result{
		Status:   resp.StatusCode,
		Duration: time.Since(start),
		CertDays: -1,
	}
	if resp.TLS != nil {
		cert := resp.TLS.PeerCertificates[0]
		res.CertDays = int(time.Until(cert.NotAfter).Hours() / 24)
	}
	return res, nil
}

// normalize добавляет https://, если схема не указана.
func normalize(url string) string {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return url
	}
	return "https://" + url
}

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, "использование: sitewatch URL...")
		os.Exit(2)
	}

	client := &http.Client{Timeout: 5 * time.Second}

	for _, arg := range os.Args[1:] {
		url := normalize(arg)
		res, err := check(client, url)
		if err != nil {
			fmt.Printf("%s  ОШИБКА: %v\n", url, err)
			continue
		}
		fmt.Printf("%s  статус=%d  время=%s  сертификат_дней=%d\n",
			url, res.Status, res.Duration.Round(time.Millisecond), res.CertDays)
	}
}
