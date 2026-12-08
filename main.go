package main
import (
        "fmt"
        "log"
        "net/http"
        "time"
)
func handler(w http.ResponseWriter, r *http.Request) {
        _, _ = fmt.Fprintln(w, "Hola grupo 6")
}
func main() {
        mux := http.NewServeMux()
        mux.HandleFunc("/", handler)
        mux.HandleFunc("/health", handler)
        srv := &http.Server{
                Addr:              ":8080",
                Handler:           mux,
                ReadHeaderTimeout: 5 * time.Second,
        }
        log.Fatal(srv.ListenAndServe())
}
