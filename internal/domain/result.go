package domain

import "time"

// Report representa o resultado do teste de carga
type Report struct {
    TotalRequests int
    StatusCount   map[int]int
    TotalTime     time.Duration
}
