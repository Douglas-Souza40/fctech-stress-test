package main

import (
    "flag"
    "fmt"
    "log"
    "os"
    "time"

    "github.com/Douglas-Souza40/fctech-stress-test.git/internal/repository"
    "github.com/Douglas-Souza40/fctech-stress-test.git/internal/usecase"
)

func main() {
    url := flag.String("url", "", "URL do serviço a ser testado")
    requests := flag.Int("requests", 0, "Número total de requests")
    concurrency := flag.Int("concurrency", 1, "Número de chamadas simultâneas")
    flag.Parse()

    if *url == "" || *requests <= 0 || *concurrency <= 0 {
        fmt.Fprintln(os.Stderr, "Uso: --url=<url> --requests=<n> --concurrency=<n>")
        flag.PrintDefaults()
        os.Exit(2)
    }

    // Build runner and execute
    runner := usecase.NewRunner()
    start := time.Now()
    report, err := runner.Run(*url, *requests, *concurrency)
    elapsed := time.Since(start)
    if err != nil {
        log.Fatalf("erro ao executar teste: %v", err)
    }

    // Ajusta tempo no relatório e imprime
    report.TotalTime = elapsed
    repository.PrintReport(report)
}
