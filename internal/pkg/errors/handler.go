package errors

import (
	"context"
	"encoding/json"
	"github.com/grpc-ecosystem/grpc-gateway/v2/runtime"
	"google.golang.org/grpc/status"
	"log"
	"net/http"
	"strconv"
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
		resp := map[string]any{
			"error":  st.Message(),
			"status": strconv.Itoa(codeFormatted),
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(runtime.HTTPStatusFromCode(st.Code()))
		err = json.NewEncoder(w).Encode(resp)
		if err != nil {
			log.Println(err)
		}
	}
}
