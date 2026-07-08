package service

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type GatewayLogEventInput struct {
	Category   string
	RRN        string
	RefID      string
	BprID      string
	Layer      string
	StepName   string
	Direction  string
	Status     string
	Code       string
	Message    string
	Request    any
	Response   any
	URL        string
	RoutePath  string
	DurationMS int64
	EventOrder int
}

type TrxGatewayLogRequest struct {
	Action      string `json:"action"`
	RRN         string `json:"rrn"`
	TrxCategory string `json:"trx_category,omitempty"`
	Limit       int    `json:"limit,omitempty"`
	Offset      int    `json:"offset,omitempty"`
}

func gatewayStatusFromCode(code string) string {
	code = strings.TrimSpace(code)

	if code == "" {
		return "PENDING"
	}

	if code == "000" {
		return "SUCCESS"
	}

	if code == "088" {
		return "TIMEOUT"
	}

	return "FAILED"
}

func toGatewayJSONRaw(v any) any {
	if v == nil {
		return nil
	}

	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}

	return string(b)
}

func getGatewayMapString(data map[string]any, key string) string {
	if data == nil {
		return ""
	}

	value, ok := data[key]
	if !ok || value == nil {
		return ""
	}

	switch v := value.(type) {
	case string:
		return strings.TrimSpace(v)
	case fmt.Stringer:
		return strings.TrimSpace(v.String())
	default:
		return strings.TrimSpace(fmt.Sprintf("%v", v))
	}
}

func addGatewayLogEvent(db *sql.DB, in GatewayLogEventInput) error {
	status := strings.ToUpper(strings.TrimSpace(in.Status))
	if status == "" {
		status = "PENDING"
	}

	_, err := db.Exec(`
		INSERT INTO trx_gateway_log_event (
			trx_category,
			rrn,
			ref_id,
			bpr_id,
			layer,
			step_name,
			direction,
			status,
			response_code,
			message,
			request_payload,
			response_payload,
			url,
			route_path,
			duration_ms,
			event_order,
			created_at
		)
		VALUES (
			$1, $2, $3, $4,
			$5, $6, $7,
			$8, $9, $10,
			$11::jsonb, $12::jsonb,
			$13, $14,
			$15, $16,
			NOW()
		)
	`,
		strings.ToUpper(strings.TrimSpace(in.Category)),
		strings.TrimSpace(in.RRN),
		strings.TrimSpace(in.RefID),
		strings.TrimSpace(in.BprID),
		strings.ToUpper(strings.TrimSpace(in.Layer)),
		strings.ToUpper(strings.TrimSpace(in.StepName)),
		strings.ToUpper(strings.TrimSpace(in.Direction)),
		status,
		strings.TrimSpace(in.Code),
		strings.TrimSpace(in.Message),
		toGatewayJSONRaw(in.Request),
		toGatewayJSONRaw(in.Response),
		strings.TrimSpace(in.URL),
		strings.TrimSpace(in.RoutePath),
		in.DurationMS,
		in.EventOrder,
	)

	return err
}

func normalizeGatewayLimitOffset(limit int, offset int) (int, int) {
	if limit <= 0 {
		limit = 200
	}
	if limit > 1000 {
		limit = 1000
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

func TrxGatewayLog(db *sql.DB, req TrxGatewayLogRequest) (map[string]any, error) {
	action := strings.ToLower(strings.TrimSpace(req.Action))

	switch action {
	case "list_by_rrn":
		return listGatewayLogByRRN(db, req)
	default:
		return map[string]any{
			"code":    "001",
			"status":  "error",
			"message": "action tidak valid",
			"data":    nil,
		}, nil
	}
}

func listGatewayLogByRRN(db *sql.DB, req TrxGatewayLogRequest) (map[string]any, error) {
	rrn := strings.TrimSpace(req.RRN)
	if rrn == "" {
		return map[string]any{
			"code":    "001",
			"status":  "error",
			"message": "rrn wajib diisi",
			"data":    nil,
		}, nil
	}

	category := strings.ToUpper(strings.TrimSpace(req.TrxCategory))
	if category == "ALL" {
		category = ""
	}

	limit, offset := normalizeGatewayLimitOffset(req.Limit, req.Offset)

	rows, err := db.Query(`
		SELECT
			id,
			trx_category,
			rrn,
			COALESCE(ref_id, '') AS ref_id,
			COALESCE(bpr_id, '') AS bpr_id,
			layer,
			step_name,
			direction,
			status,
			COALESCE(response_code, '') AS response_code,
			COALESCE(message, '') AS message,
			COALESCE(url, '') AS url,
			COALESCE(route_path, '') AS route_path,
			COALESCE(duration_ms, 0) AS duration_ms,
			event_order,
			created_at
		FROM trx_gateway_log_event
		WHERE rrn = $1
		  AND ($2 = '' OR trx_category = $2)
		ORDER BY event_order ASC, created_at ASC, id ASC
		LIMIT $3 OFFSET $4
	`, rrn, category, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	data := []map[string]any{}

	for rows.Next() {
		var (
			id          int64
			trxCat      string
			rowRRN      string
			refID       string
			bprID       string
			layer       string
			stepName    string
			direction   string
			status      string
			code        string
			message     string
			url         string
			routePath   string
			durationMS  int64
			eventOrder  int
			createdAt   sql.NullTime
		)

		if err := rows.Scan(
			&id,
			&trxCat,
			&rowRRN,
			&refID,
			&bprID,
			&layer,
			&stepName,
			&direction,
			&status,
			&code,
			&message,
			&url,
			&routePath,
			&durationMS,
			&eventOrder,
			&createdAt,
		); err != nil {
			return nil, err
		}

		var created any = nil
		if createdAt.Valid {
			created = createdAt.Time
		}

		data = append(data, map[string]any{
			"id":            id,
			"trx_category":  trxCat,
			"rrn":           rowRRN,
			"ref_id":        refID,
			"bpr_id":        bprID,
			"layer":         layer,
			"step_name":     stepName,
			"direction":     direction,
			"status":        status,
			"response_code": code,
			"message":       message,
			"url":           url,
			"route_path":    routePath,
			"duration_ms":   durationMS,
			"event_order":   eventOrder,
			"created_at":    created,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return map[string]any{
		"code":    "000",
		"status":  "success",
		"message": "Berhasil mengambil gateway log by rrn",
		"data":    data,
	}, nil
}

func nowDurationMS(start time.Time) int64 {
	return time.Since(start).Milliseconds()
}