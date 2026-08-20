package middleware

import (
	"encoding/json"
	"net/http"

	"github.com/lumen/superapp-shared-go/pkg-common"
)

func WriteResponse(w http.ResponseWriter, resp *types.Resp) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(resp)
}
