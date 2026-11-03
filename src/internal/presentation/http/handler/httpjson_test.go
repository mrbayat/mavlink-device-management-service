package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/google/uuid"

	"mavlink-device-management-service/internal/presentation/http/middleware"
)

var testActor = uuid.MustParse("01900000-0000-7000-8000-0000000000aa")

func postJSON(r http.Handler, path, body string, actor uuid.UUID) *httptest.ResponseRecorder {
	return jsonRequest(r, http.MethodPost, path, body, actor)
}

func putJSON(r http.Handler, path, body string, actor uuid.UUID) *httptest.ResponseRecorder {
	return jsonRequest(r, http.MethodPut, path, body, actor)
}

func jsonRequest(r http.Handler, method, path, body string, actor uuid.UUID) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{UserID: actor, Role: "ADMIN"}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func deleteJSON(r http.Handler, path string, actor uuid.UUID) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodDelete, path, nil)
	req = req.WithContext(middleware.WithPrincipal(req.Context(), middleware.Principal{UserID: actor, Role: "ADMIN"}))
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

type memTx struct{}

func (memTx) WithTx(ctx context.Context, fn func(context.Context) error) error { return fn(ctx) }
func (memTx) WithRepeatableRead(ctx context.Context, fn func(context.Context) error) error {
	return fn(ctx)
}
