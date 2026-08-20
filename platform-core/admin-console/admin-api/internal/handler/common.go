package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	commontypes "github.com/lumen/superapp-shared-go/pkg-common"
	"github.com/jishijipu/jishijipu-admin/admin-api/internal/logic"
)

func writeResponse(w http.ResponseWriter, resp interface{}, err error) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	var out *commontypes.Resp
	if err != nil {
		var le *logic.LogicError
		if errors.As(err, &le) {
			out = commontypes.Error(le.Code, le.Message)
		} else {
			out = commontypes.ErrorMessage(err.Error())
		}
	} else if r, ok := resp.(*commontypes.Resp); ok {
		out = r
	} else {
		out = commontypes.Success(resp)
	}

	_ = json.NewEncoder(w).Encode(out)
}
