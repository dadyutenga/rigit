package httpserver

import (
	"net/http"

	"github.com/dadyutenga/rigit/internal/httpx"
)

func JSON(w http.ResponseWriter, status int, data any) {
	httpx.JSON(w, status, data)
}

func Error(w http.ResponseWriter, status int, code, message string) {
	httpx.Error(w, status, code, message)
}
