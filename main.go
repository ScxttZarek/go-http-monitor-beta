package main

import (
    "fmt"
    "io"
    "net/http"
    "net/url"
    "os"
    "time"
)

func check(client *http.Client, address string) (int, time.Duration, error) {
    u, err := url.Parse(address)
    if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
        return 0, 0, fmt.Errorf("URL HTTP/HTTPS inválida")
    }
    start := time.Now()
    res, err := client.Get(u.String())
    elapsed := time.Since(start)
    if err != nil {
        return 0, elapsed, err
    }
    defer res.Body.Close()
    return res.StatusCode, elapsed, nil
}

func run(args []string, out, stderr io.Writer) int {
    if len(args) != 1 {
        fmt.Fprintln(stderr, "Uso: go run . <URL HTTP/HTTPS>")
        return 2
    }
    client := &http.Client{Timeout: 5 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
        return http.ErrUseLastResponse
    }}
    code, elapsed, err := check(client, args[0])
    if err != nil {
        fmt.Fprintf(stderr, "Falha: %v\n", err)
        return 1
    }
    fmt.Fprintf(out, "HTTP %d | %s\n", code, elapsed.Round(time.Millisecond))
    if code < 200 || code >= 300 {
        return 1
    }
    return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
