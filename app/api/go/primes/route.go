package route

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// エラトステネスのふるいで n 以下の素数を数える（JSON を介さない純粋な計算）
func GET(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.URL.Query().Get("n"))
	if err != nil || n <= 0 {
		n = 2000000
	}
	n = min(n, 20000000)

	composite := make([]bool, n+1)
	count := 0
	for i := 2; i <= n; i++ {
		if composite[i] {
			continue
		}
		count++
		for j := i * i; j <= n; j += i {
			composite[j] = true
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]int{"n": n, "primes": count})
}
