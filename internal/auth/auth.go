package auth

import (
	//"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	//"github.com/go-chi/chi/v5/middleware"
)

// функция с большой буквы доступна другим пакетам
func HelloTest(value string) string {
	return "Hello " + value
}

// функция с маленькой буквы доступна только своему пакету
func validateEmail(value string) bool {
	return value != ""
}

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	params := chi.URLParam(r, "*")
	w.Write([]byte(params))
}
