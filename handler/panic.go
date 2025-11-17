package handler

import "net/http"

type PanicHandler struct{}

func (h *PanicHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	panic("intentional panic")
}
