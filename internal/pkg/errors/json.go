package errors

import (
	"encoding/json"
	"google.golang.org/grpc/codes"
	"net/http"
	"strconv"
)

func ErrorJsonWrapper(w http.ResponseWriter, message string, statusCode codes.Code) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message, "status": strconv.Itoa(int(statusCode))})
}
