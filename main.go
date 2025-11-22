package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

// Простой HTTP-сервер, демонстрирующий работу с массивом чисел.
// Эндпоинты:
// GET  /array        - вернуть текущий массив (JSON)
// POST /array        - установить массив: принимает JSON-массив или строку чисел через пробел
// GET  /last         - вернуть последний элемент массива (plain text)
// POST /increment    - увеличить второй элемент на значение ?by=5 (по умолчанию 5)

type server struct {
	mu  sync.Mutex
	arr []int
}

func newServer() *server {
	return &server{arr: []int{1, 2, 3, 4, 5}}
}

func (s *server) getArray(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	a := append([]int(nil), s.arr...)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string][]int{"array": a})
}

func parsePlainNumbers(body string) []int {
	var res []int
	for _, p := range strings.Fields(body) {
		n, err := strconv.Atoi(p)
		if err != nil {
			continue
		}
		res = append(res, n)
	}
	return res
}

func (s *server) postArray(w http.ResponseWriter, r *http.Request) {
	b, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "cannot read body", http.StatusBadRequest)
		return
	}
	body := strings.TrimSpace(string(b))

	var newArr []int
	if strings.HasPrefix(body, "[") {
		if err := json.Unmarshal(b, &newArr); err != nil {
			http.Error(w, "invalid json array", http.StatusBadRequest)
			return
		}
	} else if body != "" {
		newArr = parsePlainNumbers(body)
	}

	s.mu.Lock()
	if len(newArr) > 0 {
		s.arr = newArr
	}
	a := append([]int(nil), s.arr...)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string][]int{"array": a})
}

func (s *server) getLast(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.arr) == 0 {
		http.Error(w, "array is empty", http.StatusNotFound)
		return
	}
	fmt.Fprint(w, s.arr[len(s.arr)-1])
}

func (s *server) postIncrement(w http.ResponseWriter, r *http.Request) {
	by := 5
	if v := r.URL.Query().Get("by"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			by = n
		}
	}

	s.mu.Lock()
	if len(s.arr) > 1 {
		s.arr[1] += by
	}
	a := append([]int(nil), s.arr...)
	s.mu.Unlock()

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(map[string][]int{"array": a})
}

func main() {
	srv := newServer()

	http.HandleFunc("/array", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			srv.getArray(w, r)
		case http.MethodPost:
			srv.postArray(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/last", srv.getLast)
	http.HandleFunc("/increment", srv.postIncrement)

	// Раздача статических файлов из ./static (index.html и скрипты)
	http.Handle("/", http.FileServer(http.Dir("./static")))

	addr := ":8080"
	log.Printf("Server listening on %s\n", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
