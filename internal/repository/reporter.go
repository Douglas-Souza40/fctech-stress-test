package repository

import (
    "fmt"
    "sort"

    "github.com/Douglas-Souza40/fctech-stress-test.git/internal/domain"
)

// PrintReport imprime o relatório do teste de carga
func PrintReport(r domain.Report) {
    fmt.Println("--- Relatório de Load Test ---")
    fmt.Printf("Tempo total: %v\n", r.TotalTime)
    fmt.Printf("Total de requests realizados: %d\n", r.TotalRequests)

    // Ordena as chaves para saída estável
    keys := make([]int, 0, len(r.StatusCount))
    for k := range r.StatusCount {
        keys = append(keys, k)
    }
    sort.Ints(keys)

    for _, k := range keys {
        label := fmt.Sprintf("%d", k)
        if k == 0 {
            label = "error" // nossa marca para falhas de rede
        }
        fmt.Printf("Status %s: %d\n", label, r.StatusCount[k])
    }
}
