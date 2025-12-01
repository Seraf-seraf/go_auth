package errors

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"go.uber.org/zap"
	"google.golang.org/grpc/status"
)

func NewErrorHandler() runtime.ErrorHandlerFunc {
	return func(
		ctx context.Context,
		mux *runtime.ServeMux, m runtime.Marshaler,
		w http.ResponseWriter,
		r *http.Request,
		err error,
	) {
		st, _ := status.FromError(err)
		codeFormatted := runtime.HTTPStatusFromCode(st.Code())
		apiErr := APIErrorFromStatus(st)
		resp := map[string]any{
			"error": map[string]any{
				"message": apiErr.Message,
				"type":    apiErr.Type,
				"data":    apiErr.Data,
			},
			"status": strconv.Itoa(codeFormatted),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(runtime.HTTPStatusFromCode(st.Code()))
		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			const appCtx = "errors.NewErrorHandler"
			zap.L().Error(appCtx+": encode error response", zap.Error(err))
		}
	}
}
