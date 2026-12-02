package kernel_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kernel/kernel-go-sdk"
	"github.com/kernel/kernel-go-sdk/option"
)

func TestHTTPDebugLogging(t *testing.T) {
	const (
		requestSecret   = "synthetic-request-secret"
		responseSecret  = "synthetic-response-secret"
		authOverride    = "synthetic-request-authorization"
		headerSecret    = "synthetic-custom-header-secret"
		responseCookie  = "synthetic-response-cookie"
		queryCredential = "synthetic-query-credential"
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(req.Body).Decode(&body); err != nil || body["password"] != requestSecret {
			t.Errorf("unexpected request body %v: %v", body, err)
		}
		if req.Method != http.MethodPost || req.URL.Query().Get("token") != queryCredential {
			t.Errorf("unexpected method or URL: %s %s", req.Method, req.URL)
		}
		if got := req.Header.Get("Authorization"); got != "Bearer "+authOverride {
			t.Errorf("unexpected authorization: %q", got)
		}
		if got := req.Header.Get("X-Credential"); got != headerSecret {
			t.Errorf("unexpected custom header: %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		http.SetCookie(w, &http.Cookie{Name: "session", Value: responseCookie})
		w.WriteHeader(http.StatusCreated)
		if err := json.NewEncoder(w).Encode(map[string]string{"key": responseSecret}); err != nil {
			t.Error(err)
		}
	}))
	defer server.Close()

	for _, mode := range []string{"disabled", "custom logger", "default logger"} {
		t.Run(mode, func(t *testing.T) {
			var output bytes.Buffer
			defaultWriter := log.Writer()
			log.SetOutput(&output)
			t.Cleanup(func() { log.SetOutput(defaultWriter) })

			opts := []option.RequestOption{option.WithBaseURL(server.URL), option.WithAPIKey("synthetic-client-key")}
			switch mode {
			case "custom logger":
				opts = append(opts, option.WithDebugLog(log.New(&output, "", 0)))
			case "default logger":
				opts = append(opts, option.WithDebugLog(nil))
			}

			client := kernel.NewClient(opts...)
			var responseBody map[string]string
			var response *http.Response
			err := client.Post(context.Background(), "/test?token="+queryCredential, map[string]string{"password": requestSecret}, &responseBody,
				option.WithHeader("Authorization", "Bearer "+authOverride), option.WithHeader("X-Credential", headerSecret), option.WithResponseInto(&response))
			if err != nil {
				t.Fatal(err)
			}
			if responseBody["key"] != responseSecret || response.Header.Get("Set-Cookie") != "session="+responseCookie {
				t.Fatalf("unexpected response body or headers: %v %v", responseBody, response.Header)
			}

			logged := output.String()
			if mode == "disabled" {
				if logged != "" {
					t.Fatalf("unexpected logs with middleware disabled: %s", logged)
				}
				return
			}
			for _, secret := range []string{requestSecret, responseSecret, authOverride, headerSecret, responseCookie, queryCredential} {
				if strings.Contains(logged, secret) {
					t.Errorf("HTTP logs contain %q", secret)
				}
			}
			if !strings.Contains(logged, "HTTP Request: POST") || !strings.Contains(logged, "HTTP Response: POST 201") {
				t.Fatalf("missing method or status in logs: %s", logged)
			}
		})
	}
}
