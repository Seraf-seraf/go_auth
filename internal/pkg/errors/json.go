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
	resp := map[string]interface{}{
		"error":  apiErr.Message,
		"status": strconv.Itoa(httpStatus),
		"type":   apiErr.Type,
	}

	_ = json.NewEncoder(w).Encode(resp)
}
