package endpoints

import "net/http"

// Nel tuo network.StartServer o nel router principale:
// http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
//     w.WriteHeader(http.StatusOK)
//     w.Write([]byte("OK"))
// })

// HealthCheckHandler risponde con un HTTP 200 OK per i controlli di Docker
func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
