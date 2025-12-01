package errors

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
)

func ErrorJsonWrapper(w http.ResponseWriter, apiErr *APIError) {
	if apiErr == nil {
		apiErr = NewInternalError("internal error")
	}

	w.Header().Set("Content-Type", "application/json")
	httpStatus := runtime.HTTPStatusFromCode(apiErr.Code())

	w.WriteHeader(httpStatus)
	_ = json.NewEncoder(w).Encode(map[string]interface{}{
		"error": map[string]interface{}{
			"message": apiErr.Message,
			"type":    apiErr.Type,
			"data":    apiErr.Data,
		},
		"status": strconv.Itoa(httpStatus),
	})
}
