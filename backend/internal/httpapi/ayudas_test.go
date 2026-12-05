package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
)

var ok200 = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })

func leerCodigo(rec *httptest.ResponseRecorder) string {
	var p struct {
		Codigo string `json:"codigo"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &p)
	return p.Codigo
}
