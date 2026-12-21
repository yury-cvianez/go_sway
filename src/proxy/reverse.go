package proxy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go_away/src/machine"
	"go_away/src/referral"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"strings"
	"syscall"
)

type ctxKey string

const keywritError ctxKey = "rewriteError"

type rewriteState struct {
	err error
}

type errorCheckTransport struct {
	base http.RoundTripper
}

func (t *errorCheckTransport) RoundTrip(req *http.Request) (*http.Response, error) {

	if state, ok := req.Context().Value(keywritError).(*rewriteState); ok && state.err != nil {
		return nil, state.err
	}

	return t.base.RoundTrip(req)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Retry-After", "30")
	w.WriteHeader(status)

	_ = json.NewEncoder(w).Encode(map[string]string{
		"error": message,
	})
}

func GoServer(machine *machine.TicketMachine) error {

	proxy := &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {

			state := &rewriteState{}
			ctx := context.WithValue(r.Out.Context(), keywritError, state)
			r.Out = r.Out.WithContext(ctx)

			destiny, error := referral.OpenInternalRequest(machine)
			if error != nil {
				state.err = error
				return
			}

			r.SetURL(&destiny)
		},
		Transport: &errorCheckTransport{
			base: http.DefaultTransport,
		},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {

			log.Printf("Proxy error in %s - %s: %v", r.Method, r.URL.Path, err)

			if state, ok := r.Context().Value(keywritError).(*rewriteState); ok && state.err != nil {
				http.Error(w, fmt.Sprintf("%v", state.err), http.StatusServiceUnavailable)
				return
			}

			status := http.StatusBadGateway
			msg := "Bad Gateway"

			var netErr net.Error

			switch {
			case errors.As(err, &netErr) && netErr.Timeout():
				status = http.StatusGatewayTimeout
				msg = "Gateway Timeout"

			case errors.Is(err, syscall.ECONNREFUSED) || strings.Contains(err.Error(), "no Host in request URL"):
				status = http.StatusServiceUnavailable
				msg = "Service Unavailable right now"

			default:
				status = http.StatusBadGateway
				msg = "Bad Gateway"
			}

			writeJSONError(w, status, msg)
		},
	}

	fmt.Println("\nProxy listening port :3000")

	if err := http.ListenAndServe(":3000", proxy); err != nil {
		return fmt.Errorf("Error starting proxy: %w", err)
	}

	return nil
}
