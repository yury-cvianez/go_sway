package proxy

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go_away/src/machine"
	"go_away/src/referral"
	"io"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type ctxKey string

const keywritError ctxKey = "rewriteError"

type rewriteState struct {
	err error
}

type retryTransport struct {
	retry      http.RoundTripper
	getNextURL func() (url.URL, error)
}

type errorCheckTransport struct {
	base http.RoundTripper
}

func isIdempotent(method string) bool {

	var Idempotent = []string{
		http.MethodGet,
		http.MethodHead,
		http.MethodOptions,
		http.MethodTrace,
		http.MethodPut,
		http.MethodDelete,
	}

	for _, m := range Idempotent {
		if method == m {
			return true
		}
	}

	return false
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {

	if !isIdempotent(req.Method) {
		return t.retry.RoundTrip(req)
	}

	var bodyBytes []byte

	if req.Body != nil {
		var err error
		bodyBytes, err = io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		req.Body.Close()
		req.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	}

	resp, err := t.retry.RoundTrip(req)
	if err != nil ||
		(resp != nil && resp.StatusCode == http.StatusBadGateway) {

		if resp != nil && resp.Body != nil {
			resp.Body.Close()
		}
		fmt.Println("Primeira tentativa falhou, reenviando requisição...")

		destiny, err := t.getNextURL()
		if err != nil {
			return nil, err
		}

		retryReq := req.Clone(req.Context())
		retryReq.URL.Scheme = destiny.Scheme
		retryReq.URL.Host = destiny.Host
		retryReq.Host = destiny.Host

		if bodyBytes != nil {
			retryReq.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		return t.retry.RoundTrip(retryReq)

	}

	return resp, err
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
			base: &retryTransport{
				retry: http.DefaultTransport,
				getNextURL: func() (url.URL, error) {
					return referral.OpenInternalRequest(machine)
				},
			},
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
