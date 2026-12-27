package main

import (
	"bufio"
	"flag"
	"fmt"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// Result описывает итог одной проверки (похоже на dataclass в Python).
type Result struct {
	URL        string
	Status     int
	Duration   time.Duration
	CertDays   int // -1, если сайт без TLS
	CertExpiry time.Time
	Err        error
}

func check(client *http.Client, url string) Result {
	start := time.Now()

	resp, err := client.Get(url)
	if err != nil {
		return Result{URL: url, Err: err}
	}
	defer resp.Body.Close()

	res := Result{
		URL:      url,
		Status:   resp.StatusCode,
		Duration: time.Since(start),
		CertDays: -1,
	}
	if resp.TLS != nil {
		cert := resp.TLS.PeerCertificates[0]
		res.CertDays = int(time.Until(cert.NotAfter).Hours() / 24)
		res.CertExpiry = cert.NotAfter
	}
	return res
}

// checkAll проверяет все сайты одновременно и сохраняет порядок списка.
func checkAll(client *http.Client, urls []string) []Result {
	results := make([]Result, len(urls))
	var wg sync.WaitGroup

	for i, url := range urls {
		wg.Go(func() {
			results[i] = check(client, url)
		})
	}

	wg.Wait()
	return results
}

// readSites читает адреса из файла: по одному в строке, # начинает комментарий.
func readSites(path string) ([]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var sites []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		sites = append(sites, line)
	}
	return sites, scanner.Err()
}

// normalize добавляет https://, если схема не указана.
func normalize(url string) string {
	if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
		return url
	}
	return "https://" + url
}

// version подставляется при сборке через -ldflags.
var version = "dev"

func main() {
	path := flag.String("f", "", "файл со списком сайтов")
	timeout := flag.Duration("timeout", 5*time.Second, "таймаут одной проверки")
	listen := flag.String("listen", "", "адрес для /metrics, например :9900")
	interval := flag.Duration("interval", 30*time.Second, "пауза между проверками")
	showVersion := flag.Bool("version", false, "показать версию")
	flag.Parse()
	if *showVersion {
		fmt.Println("sitewatch", version)
		return
	}
	urls := flag.Args()
	if *path != "" {
		sites, err := readSites(*path)
		if err != nil {
			fmt.Fprintln(os.Stderr, "не удалось прочитать список:", err)
			os.Exit(1)
		}
		urls = append(urls, sites...)
	}
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "использование: sitewatch [-f файл] [-timeout 5s] URL...")
		os.Exit(2)
	}
	for i := range urls {
		urls[i] = normalize(urls[i])
	}

	// без повторного использования соединений каждый замер честный
	client := &http.Client{
		Timeout: *timeout,
		Transport: &http.Transport{
			Proxy:             http.ProxyFromEnvironment,
			DisableKeepAlives: true,
		},
	}
	if *listen != "" {
		if err := serve(*listen, *interval, client, urls); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	start := time.Now()
	for _, res := range checkAll(client, urls) {
		if res.Err != nil {
			fmt.Printf("%s  ОШИБКА: %v\n", res.URL, res.Err)
			continue
		}
		fmt.Printf("%s  статус=%d  время=%s  сертификат_дней=%d\n",
			res.URL, res.Status, res.Duration.Round(time.Millisecond), res.CertDays)
	}
	fmt.Printf("проверено %d за %s\n", len(urls), time.Since(start).Round(time.Millisecond))
}
