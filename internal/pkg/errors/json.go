package errors

import (
	"encoding/json"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/codes"
	"net/http"
	"strconv"
)

func ErrorJsonWrapper(w http.ResponseWriter, message string, statusCode codes.Code) {
	w.Header().Set("Content-Type", "application/json")
	httpStatus := runtime.HTTPStatusFromCode(statusCode)

	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(map[string]string{
		"error":  message,
		"status": strconv.Itoa(httpStatus),
	})
}
