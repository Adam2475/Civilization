package endpoints

import "net/http"

// HealthCheckHandler risponde con un HTTP 200 OK per i controlli di Docker
func HealthCheckHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
