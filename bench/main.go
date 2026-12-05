// bench は標準ライブラリだけで書いた簡易的な負荷生成ツール。
//
//	go run ./bench -url http://localhost:3000/api/go/hello -c 32 -d 15s
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"sort"
	"sync"
	"time"
)

type result struct {
	URL         string  `json:"url"`
	Concurrency int     `json:"concurrency"`
	Seconds     float64 `json:"seconds"`
	Requests    int     `json:"requests"`
	Errors      int     `json:"errors"`
	RPS         float64 `json:"rps"`
	P50Ms       float64 `json:"p50_ms"`
	P99Ms       float64 `json:"p99_ms"`
}

func main() {
	url := flag.String("url", "", "計測対象の URL")
	concurrency := flag.Int("c", 32, "同時接続数")
	duration := flag.Duration("d", 15*time.Second, "計測時間")
	warmup := flag.Duration("warmup", 3*time.Second, "ウォームアップ時間（結果に含めない）")
	asJSON := flag.Bool("json", false, "結果を JSON で出力する")
	flag.Parse()
	if *url == "" {
		flag.Usage()
		os.Exit(2)
	}

	client := &http.Client{
		Transport: &http.Transport{
			MaxIdleConns:        *concurrency,
			MaxIdleConnsPerHost: *concurrency,
		},
		Timeout: 30 * time.Second,
	}

	run := func(d time.Duration) ([]time.Duration, int) {
		var (
			mu        sync.Mutex
			latencies []time.Duration
			errs      int
			wg        sync.WaitGroup
		)
		deadline := time.Now().Add(d)
		for range *concurrency {
			wg.Add(1)
			go func() {
				defer wg.Done()
				var local []time.Duration
				localErrs := 0
				for time.Now().Before(deadline) {
					start := time.Now()
					resp, err := client.Get(*url)
					if err != nil {
						localErrs++
						continue
					}
					io.Copy(io.Discard, resp.Body)
					resp.Body.Close()
					if resp.StatusCode != http.StatusOK {
						localErrs++
						continue
					}
					local = append(local, time.Since(start))
				}
				mu.Lock()
				latencies = append(latencies, local...)
				errs += localErrs
				mu.Unlock()
			}()
		}
		wg.Wait()
		return latencies, errs
	}

	run(*warmup)
	start := time.Now()
	latencies, errs := run(*duration)
	elapsed := time.Since(start).Seconds()

	sort.Slice(latencies, func(i, j int) bool { return latencies[i] < latencies[j] })
	percentile := func(p float64) float64 {
		if len(latencies) == 0 {
			return 0
		}
		i := int(float64(len(latencies)-1) * p)
		return float64(latencies[i].Microseconds()) / 1000
	}

	res := result{
		URL:         *url,
		Concurrency: *concurrency,
		Seconds:     elapsed,
		Requests:    len(latencies),
		Errors:      errs,
		RPS:         float64(len(latencies)) / elapsed,
		P50Ms:       percentile(0.50),
		P99Ms:       percentile(0.99),
	}
	if *asJSON {
		json.NewEncoder(os.Stdout).Encode(res)
		return
	}
	fmt.Printf("%s\n  requests: %d (errors: %d)\n  rps:      %.0f\n  p50:      %.2f ms\n  p99:      %.2f ms\n",
		res.URL, res.Requests, res.Errors, res.RPS, res.P50Ms, res.P99Ms)
}
