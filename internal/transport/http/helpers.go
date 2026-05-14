package transporthttp

import (
	"encoding/json"
	"net/http"
)

// записывает переданные данные в формате JSON в ResponseWriter и устанавливает
// соответствующий тип содержимого. Также записывает указанный HTTP-статус.
func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if data != nil {
		_ = json.NewEncoder(w).Encode(data)
	}
}

// записывает ответ об ошибке в формате JSON с указанным сообщением и HTTP-стату
func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}
