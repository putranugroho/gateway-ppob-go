package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"gateway-ppob-go/database"
	"gateway-ppob-go/service"
)

func validateTrxGatewayLog(req service.TrxGatewayLogRequest) []map[string]any {
	var errs []map[string]any
	action := strings.ToLower(strings.TrimSpace(req.Action))

	if isBlank(req.Action) {
		errs = append(errs, validationItem("action", "action is required"))
		return errs
	}

	switch action {
	case "list_by_rrn":
		if isBlank(req.RRN) {
			errs = append(errs, validationItem("rrn", "rrn is required"))
		}
	default:
		errs = append(errs, validationItem("action", "unsupported action"))
	}

	return errs
}

func TrxGatewayLogHandler(w http.ResponseWriter, r *http.Request) {
	if !methodGuardPOST(w, r) {
		return
	}

	var req service.TrxGatewayLogRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		badRequest(w, "Invalid request body")
		return
	}

	if errs := validateTrxGatewayLog(req); len(errs) > 0 {
		badRequest(w, errs)
		return
	}

	res, err := service.TrxGatewayLog(database.DB, req)
	if err != nil {
		serverError(w, err)
		return
	}

	writeJSON(w, res)
}