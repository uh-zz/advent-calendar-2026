package route

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
)

type order struct {
	ID       int    `json:"id"`
	Category string `json:"category"`
	Amount   int    `json:"amount"`
	Quantity int    `json:"quantity"`
}

type summary struct {
	Category string `json:"category"`
	Orders   int    `json:"orders"`
	Quantity int    `json:"quantity"`
	Revenue  int    `json:"revenue"`
}

var categories = []string{"book", "food", "game", "music", "sport", "tool", "toy", "wear"}

// 線形合同法で決定的な注文データを作る（TypeScript 版と同じ結果になる）
func generate(n int) []order {
	seed := uint32(42)
	next := func() uint32 {
		seed = seed*1664525 + 1013904223
		return seed
	}
	orders := make([]order, n)
	for i := range orders {
		orders[i] = order{
			ID:       i + 1,
			Category: categories[next()%uint32(len(categories))],
			Amount:   int(next()%10000) + 100,
			Quantity: int(next()%5) + 1,
		}
	}
	return orders
}

func GET(w http.ResponseWriter, r *http.Request) {
	n, err := strconv.Atoi(r.URL.Query().Get("n"))
	if err != nil || n <= 0 {
		n = 20000
	}
	n = min(n, 200000)

	// 1. 生成 → 2. JSON にエンコード → 3. デコード → 4. カテゴリ別に集計
	payload, err := json.Marshal(generate(n))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var orders []order
	if err := json.Unmarshal(payload, &orders); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	byCategory := map[string]*summary{}
	for _, o := range orders {
		s, ok := byCategory[o.Category]
		if !ok {
			s = &summary{Category: o.Category}
			byCategory[o.Category] = s
		}
		s.Orders++
		s.Quantity += o.Quantity
		s.Revenue += o.Amount * o.Quantity
	}
	summaries := make([]*summary, 0, len(byCategory))
	for _, s := range byCategory {
		summaries = append(summaries, s)
	}
	sort.Slice(summaries, func(i, j int) bool { return summaries[i].Category < summaries[j].Category })

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"n":            n,
		"payloadBytes": len(payload),
		"summaries":    summaries,
	})
}
