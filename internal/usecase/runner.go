package usecase

import (
    "context"
    "net/http"
    "sync"
    "time"

    "github.com/Douglas-Souza40/fctech-stress-test.git/internal/domain"
    "github.com/Douglas-Souza40/fctech-stress-test.git/internal/infra"
)

type Runner struct{
    client *http.Client
}

func NewRunner() *Runner {
    return NewRunnerWithClient(infra.NewHTTPClient(10 * time.Second))
}

// NewRunnerWithClient cria um Runner usando um http.Client injetado (útil para testes)
func NewRunnerWithClient(c *http.Client) *Runner {
    return &Runner{client: c}
}

// Run executa o teste de carga
func (r *Runner) Run(url string, totalRequests int, concurrency int) (domain.Report, error) {
    jobs := make(chan struct{})
    results := make(chan int)

    // Contador de status
    statusCount := make(map[int]int)
    var mu sync.Mutex

    // Workers
    var wg sync.WaitGroup
    wg.Add(concurrency)
    for i := 0; i < concurrency; i++ {
        go func() {
            defer wg.Done()
            for range jobs {
                // cada request com contexto curto
                ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
                req, _ := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
                resp, err := r.client.Do(req)
                if err != nil {
                    // network error - use 0 as pseudo-status
                    results <- 0
                    cancel()
                    continue
                }
                status := resp.StatusCode
                // consumir body rapidamente para permitir reuse
                resp.Body.Close()
                results <- status
                cancel()
            }
        }()
    }

    // Goroutine que fecha results quando todos os workers terminarem
    go func() {
        wg.Wait()
        close(results)
    }()

    // Enfileira jobs
    go func() {
        for i := 0; i < totalRequests; i++ {
            jobs <- struct{}{}
        }
        close(jobs)
    }()

    // Coleta results
    count := 0
    for status := range results {
        mu.Lock()
        statusCount[status]++
        mu.Unlock()
        count++
    }

    report := domain.Report{
        TotalRequests: count,
        StatusCount:   statusCount,
    }
    return report, nil
}
