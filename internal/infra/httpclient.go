package infra

import (
    "net"
    "net/http"
    "time"
)

// NewHTTPClient cria um cliente HTTP com timeouts e transporte configurado
func NewHTTPClient(timeout time.Duration) *http.Client {
    tr := &http.Transport{
        DialContext: (&net.Dialer{
            Timeout:   30 * time.Second,
            KeepAlive: 30 * time.Second,
        }).DialContext,
        MaxIdleConns:          100,
        IdleConnTimeout:       90 * time.Second,
        TLSHandshakeTimeout:   10 * time.Second,
        ExpectContinueTimeout: 1 * time.Second,
    }
    return &http.Client{
        Transport: tr,
        Timeout:   timeout,
    }
}
