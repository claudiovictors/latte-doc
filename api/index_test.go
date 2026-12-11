package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestVercelHandlerRoutes(t *testing.T) {
	cases := []struct {
		path       string
		wantStatus int
		wantSubstr string
	}{
		{"/", http.StatusOK, "Quem constrói o Latte"},
		{"/docs", http.StatusOK, "Sua Primeira Aplicação Latte"},
		{"/docs/roteamento", http.StatusOK, "Radix Tree"},
		{"/docs/middlewares", http.StatusOK, "Middlewares Nativos"},
		{"/docs/request-response", http.StatusOK, "sync.Pool"},
		{"/docs/api-json", http.StatusOK, "API CRUD de Tarefas"},
		{"/docs/arquivos-estaticos", http.StatusOK, "SendFile"},
		{"/docs/error-handling", http.StatusOK, "ErrorHandler"},
		{"/search?q=middleware", http.StatusOK, `"results"`},
		{"/docs/nao-existe", http.StatusNotFound, "Página não encontrada"},
	}

	for _, tc := range cases {
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		rec := httptest.NewRecorder()
		Handler(rec, req)

		if rec.Code != tc.wantStatus {
			t.Errorf("GET %s: status = %d, want %d", tc.path, rec.Code, tc.wantStatus)
		}
		if !strings.Contains(rec.Body.String(), tc.wantSubstr) {
			t.Errorf("GET %s: body missing %q", tc.path, tc.wantSubstr)
		}
		if got := rec.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Errorf("GET %s: missing SecureHeaders X-Content-Type-Options=nosniff (got %q)", tc.path, got)
		}
	}
}
