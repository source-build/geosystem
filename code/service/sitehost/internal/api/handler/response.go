package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
	"sourcebuild.cn/code/microservices/sitehost/internal/api/types"
)

func writeError(w http.ResponseWriter, r *http.Request, err error, jsonResponse bool) {
	var publicErr *types.PublicError
	if !errors.As(err, &publicErr) {
		publicErr = &types.PublicError{Kind: types.ErrorUnavailable, Message: "service unavailable", Cause: err}
	}
	status, code := http.StatusServiceUnavailable, 10500
	switch publicErr.Kind {
	case types.ErrorNotFound:
		status, code = http.StatusNotFound, 10400
	case types.ErrorInvalidRequest:
		status, code = http.StatusBadRequest, 10400
	case types.ErrorBadGateway:
		status = http.StatusBadGateway
	}
	if publicErr.Cause != nil {
		flog.Error("sitehost request failed", zap.Int("status", status))
	}
	if jsonResponse {
		writePublicJSON(w, r, status, code, publicErr.Message, nil)
		return
	}
	if status == http.StatusNotFound {
		http.NotFound(w, r)
		return
	}
	http.Error(w, publicErr.Message, status)
}

func writeDocument(w http.ResponseWriter, r *http.Request, document types.Document, err error) {
	if err != nil {
		writeError(w, r, err, false)
		return
	}
	if document.Redirect != "" {
		http.Redirect(w, r, document.Redirect, http.StatusPermanentRedirect)
		return
	}
	if document.CSP != "" {
		w.Header().Set("Content-Security-Policy", document.CSP)
	}
	if document.ReferrerPolicy != "" {
		w.Header().Set("Referrer-Policy", document.ReferrerPolicy)
	}
	w.Header().Set("Content-Type", document.ContentType)
	w.Header().Set("Content-Length", strconv.Itoa(len(document.Body)))
	if r.Method != http.MethodHead {
		_, _ = w.Write(document.Body)
	}
}

func writePublicJSON(w http.ResponseWriter, r *http.Request, status, code int, message string, result any) {
	body, err := json.Marshal(fit.H{"code": code, "msg": message, "result": result})
	if err != nil {
		body = []byte(`{"code":10500,"msg":"service unavailable","result":null}`)
		status = http.StatusServiceUnavailable
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Length", strconv.Itoa(len(body)))
	w.WriteHeader(status)
	if r.Method != http.MethodHead {
		_, _ = w.Write(body)
	}
}
