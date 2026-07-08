package service

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"
	"time"
)

type PPOBRequest struct {
	APIKey      string  `json:"-"`
	NoHP        string  `json:"no_hp"`
	BprID       string  `json:"bpr_id"`
	NoRek       string  `json:"no_rek"`
	ProductName string  `json:"product_name"`
	TrxCode     string  `json:"trx_code"`
	TrxType     string  `json:"trx_type"`
	Amount      float64 `json:"amount"`
	ByLayanan   float64 `json:"by_layanan"`
	FeeBPR      float64 `json:"fee_bpr"`
	MPIN        string  `json:"mpin"`
	TglTrans    string  `json:"tgl_trans"`
	TglTransmis string  `json:"tgl_transmis"`
	RRN         string  `json:"rrn"`
	URLCore     string  `json:"url_core,omitempty"`
}

type COREPPOBPayload struct {
	BprID       string         `json:"bpr_id"`
	TrxCode     string         `json:"trx_code"`
	TrxType     string         `json:"trx_type"`
	NoHP        string         `json:"no_hp"`
	NoRek       string         `json:"no_rek"`
	Amount      float64        `json:"amount"`
	ByLayanan   float64        `json:"by_layanan"`
	FeeBPR      float64        `json:"fee_bpr"`
	TglTrans    string         `json:"tgl_trans"`
	TglTransmis string         `json:"tgl_transmis"`
	ProductName string         `json:"product_name"`
	RRN         string         `json:"rrn"`
	Batch       string         `json:"batch"`
	Data        map[string]any `json:"data"`
}

func asString(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return fmt.Sprintf("%.0f", x)
	case float32:
		return fmt.Sprintf("%.0f", x)
	case int:
		return fmt.Sprintf("%d", x)
	case int64:
		return fmt.Sprintf("%d", x)
	case int32:
		return fmt.Sprintf("%d", x)
	case bool:
		if x {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprintf("%v", v)
	}
}

func resolvedAPIKey(incoming string) string {
	incoming = strings.TrimSpace(incoming)
	if incoming != "" {
		return incoming
	}
	return strings.TrimSpace(os.Getenv("API_KEY"))
}

func envFirst(keys ...string) string {
	for _, key := range keys {
		value := strings.TrimSpace(os.Getenv(key))
		if value != "" {
			return value
		}
	}
	return ""
}

func resolvedCMSAPIKey() (string, error) {
	key := envFirst("API_KEY_CMS", "CMS_API_KEY", "CMS_GATEWAY_API_KEY")
	if key == "" {
		return "", fmt.Errorf("API_KEY_CMS env is empty")
	}
	return key, nil
}

func resolvedCoreAPIKey() (string, error) {
	key := envFirst("API_KEY_CORE", "CORE_API_KEY", "CORE_GATEWAY_API_KEY")
	if key == "" {
		return "", fmt.Errorf("API_KEY_CORE env is empty")
	}
	return key, nil
}

func connectJSON(sourceName, baseURL, route string, payload any, apiKey string, timeout time.Duration, withAPIKey bool) (map[string]any, error) {
	client := &http.Client{Timeout: timeout}

	var body io.Reader
	var rawPayload []byte
	if payload != nil {
		rawPayload, _ = json.Marshal(payload)
		body = bytes.NewBuffer(rawPayload)
	}

	url := strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(route, "/")
	req, err := http.NewRequest(http.MethodPost, url, body)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Content-Type", "application/json")

	if withAPIKey {
		key := strings.TrimSpace(apiKey)
		if key != "" {
			req.Header.Set("api-key", key)
		}
	}

	log.Printf("[GATEWAY][%s][REQUEST] URL=%s", sourceName, url)
	log.Printf("[GATEWAY][%s][REQUEST][BODY] %s", sourceName, string(rawPayload))

	resp, err := client.Do(req)
	if err != nil {
		log.Printf("[GATEWAY][%s][ERROR] URL=%s ERR=%v", sourceName, url, err)

		msg := strings.ToLower(err.Error())

		if strings.Contains(msg, "context deadline exceeded") || strings.Contains(msg, "timeout") {
			return map[string]any{
				"code":    "088",
				"status":  "ECONNABORTED",
				"message": fmt.Sprintf("%s Connection Timeout", sourceName),
				"data": map[string]any{
					"source": sourceName,
					"url":    url,
				},
			}, nil
		}

		if strings.Contains(msg, "no such host") {
			return map[string]any{
				"code":    "088",
				"status":  "ENOTFOUND",
				"message": fmt.Sprintf("%s Failed To Connect", sourceName),
				"data": map[string]any{
					"source": sourceName,
					"url":    url,
				},
			}, nil
		}

		return map[string]any{
			"code":    "099",
			"status":  "Failed",
			"message": err.Error(),
			"data": map[string]any{
				"source": sourceName,
				"url":    url,
			},
		}, nil
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(resp.Body)
	rawBody := strings.TrimSpace(string(raw))

	log.Printf("[GATEWAY][%s][RESPONSE] URL=%s HTTP_STATUS=%d", sourceName, url, resp.StatusCode)
	log.Printf("[GATEWAY][%s][RESPONSE][BODY] %s", sourceName, rawBody)

	var result map[string]any
	unmarshalErr := json.Unmarshal(raw, &result)

	if unmarshalErr != nil || result == nil {
		log.Printf("[GATEWAY][%s][UNMARSHAL_ERROR] URL=%s ERR=%v", sourceName, url, unmarshalErr)

		return map[string]any{
			"code":    "E97",
			"status":  "error",
			"message": fmt.Sprintf("Invalid %s response", sourceName),
			"data": map[string]any{
				"source":        sourceName,
				"url":           url,
				"route":         route,
				"http_status":   resp.StatusCode,
				"raw_body":      rawBody,
				"payload":       string(rawPayload),
				"unmarshal_err": fmt.Sprintf("%v", unmarshalErr),
			},
		}, nil
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		result["_http_status"] = resp.StatusCode
		result["_source"] = sourceName
		result["_url"] = url
	}

	return result, nil
}

func cmsBaseURL() (string, error) {
	base := strings.TrimSpace(os.Getenv("CMS_GATEWAY_URL"))
	if base == "" {
		return "", fmt.Errorf("CMS_GATEWAY_URL env is empty")
	}
	return base, nil
}

func resolveCoreBaseURL(incomingURL string) (string, error) {
	base := strings.TrimSpace(incomingURL)
	if base == "" {
		return "", fmt.Errorf("url_core is empty")
	}
	return base, nil
}

func connectCMSValidation(req PPOBRequest) (map[string]any, error) {
	base, err := cmsBaseURL()
	if err != nil {
		return nil, err
	}

	payload := map[string]any{
		"no_hp":        req.NoHP,
		"bpr_id":       req.BprID,
		"no_rek":       req.NoRek,
		"product_name": req.ProductName,
		"trx_code":     req.TrxCode,
		"trx_type":     req.TrxType,
		"amount":       req.Amount,
		"by_layanan":   req.ByLayanan,
		"fee_bpr":      req.FeeBPR,
		"mpin":         req.MPIN,
		"tgl_trans":    req.TglTrans,
		"tgl_transmis": req.TglTransmis,
		"rrn":          req.RRN,
	}

	cmsAPIKey, err := resolvedCMSAPIKey()
	if err != nil {
		return nil, err
	}

	return connectJSON("CMS", base, "cms/validasi/transaksi-ppob", payload, cmsAPIKey, 50*time.Second, true)
}

func connectCOREPPOB(coreURL string, payload any) (map[string]any, error) {
	base, err := resolveCoreBaseURL(coreURL)
	if err != nil {
		return nil, err
	}
	coreAPIKey, err := resolvedCoreAPIKey()
	if err != nil {
		return nil, err
	}
	return connectJSON("CORE", base, "ppob", payload, coreAPIKey, 50*time.Second, true)
}

func mapCMSDataToCOREPayload(cmsData map[string]any) map[string]any {
	return map[string]any{
		"bpr_id":       cmsData["bpr_id"],
		"trx_code":     cmsData["trx_code"],
		"trx_type":     cmsData["trx_type"],
		"no_hp":        cmsData["no_hp"],
		"no_rek":       cmsData["no_rek"],
		"amount":       cmsData["amount"],
		"by_layanan":   cmsData["by_layanan"],
		"fee_bpr":      cmsData["fee_bpr"],
		"tgl_trans":    cmsData["tgl_trans"],
		"tgl_transmis": cmsData["tgl_transmis"],
		"product_name": cmsData["product_name"],
		"rrn":          cmsData["rrn"],
		"batch":        cmsData["batch"],
		"data":         cmsData["data"],
	}
}

func PPOB(db *sql.DB, req PPOBRequest) (map[string]any, error) {
	startedAt := time.Now()

	log.Printf("[SERVICE][PPOB][INCOMING_REQUEST] %+v", req)

	_ = addGatewayLogEvent(db, GatewayLogEventInput{
		Category:   "PPOB",
		RRN:        req.RRN,
		BprID:      req.BprID,
		Layer:      "GATEWAY_IBPR",
		StepName:   "REQUEST_RECEIVED",
		Direction:  "IN",
		Status:     "SUCCESS",
		Message:    "Gateway IBPR menerima request PPOB dari middleware",
		Request:    req,
		EventOrder: 10,
	})

	_ = addGatewayLogEvent(db, GatewayLogEventInput{
		Category:   "PPOB",
		RRN:        req.RRN,
		BprID:      req.BprID,
		Layer:      "GATEWAY_CMS",
		StepName:   "CALL_CMS_VALIDATION",
		Direction:  "OUT",
		Status:     "PENDING",
		Message:    "Gateway IBPR mengirim validasi PPOB ke Gateway CMS",
		Request:    req,
		EventOrder: 20,
	})

	cmsStartedAt := time.Now()
	cmsRes, err := connectCMSValidation(req)
	cmsDurationMS := time.Since(cmsStartedAt).Milliseconds()

	if err != nil {
		durationMS := time.Since(startedAt).Milliseconds()

		_ = addGatewayLogEvent(db, GatewayLogEventInput{
			Category:   "PPOB",
			RRN:        req.RRN,
			BprID:      req.BprID,
			Layer:      "GATEWAY_CMS",
			StepName:   "CMS_VALIDATION_RESPONSE",
			Direction:  "IN",
			Status:     "FAILED",
			Message:    err.Error(),
			DurationMS: cmsDurationMS,
			EventOrder: 30,
		})

		_ = addGatewayLogEvent(db, GatewayLogEventInput{
			Category:   "PPOB",
			RRN:        req.RRN,
			BprID:      req.BprID,
			Layer:      "GATEWAY_IBPR",
			StepName:   "FINAL_RESPONSE",
			Direction:  "OUT",
			Status:     "FAILED",
			Message:    err.Error(),
			DurationMS: durationMS,
			EventOrder: 90,
		})

		return nil, err
	}

	log.Printf("[SERVICE][PPOB][CMS_RESULT] %+v", cmsRes)

	cmsCode := getGatewayMapString(cmsRes, "code")
	cmsMessage := getGatewayMapString(cmsRes, "message")
	cmsStatus := gatewayStatusFromCode(cmsCode)

	_ = addGatewayLogEvent(db, GatewayLogEventInput{
		Category:   "PPOB",
		RRN:        req.RRN,
		BprID:      req.BprID,
		Layer:      "GATEWAY_CMS",
		StepName:   "CMS_VALIDATION_RESPONSE",
		Direction:  "IN",
		Status:     cmsStatus,
		Code:       cmsCode,
		Message:    cmsMessage,
		Response:   cmsRes,
		DurationMS: cmsDurationMS,
		EventOrder: 30,
	})

	if cmsCode != "000" {
		durationMS := time.Since(startedAt).Milliseconds()

		_ = addGatewayLogEvent(db, GatewayLogEventInput{
			Category:   "PPOB",
			RRN:        req.RRN,
			BprID:      req.BprID,
			Layer:      "GATEWAY_IBPR",
			StepName:   "FINAL_RESPONSE",
			Direction:  "OUT",
			Status:     cmsStatus,
			Code:       cmsCode,
			Message:    cmsMessage,
			Response:   cmsRes,
			DurationMS: durationMS,
			EventOrder: 90,
		})

		return cmsRes, nil
	}

	cmsData, ok := cmsRes["data"].(map[string]any)
	if !ok || cmsData == nil {
		res := map[string]any{
			"code":    "E97",
			"status":  "error",
			"message": "Invalid CMS validation response",
			"data": map[string]any{
				"source": "CMS",
				"body":   cmsRes,
			},
		}

		durationMS := time.Since(startedAt).Milliseconds()

		_ = addGatewayLogEvent(db, GatewayLogEventInput{
			Category:   "PPOB",
			RRN:        req.RRN,
			BprID:      req.BprID,
			Layer:      "GATEWAY_CMS",
			StepName:   "CMS_DATA_VALIDATE",
			Direction:  "INTERNAL",
			Status:     "FAILED",
			Code:       "E97",
			Message:    "Invalid CMS validation response",
			Response:   res,
			DurationMS: durationMS,
			EventOrder: 35,
		})

		_ = addGatewayLogEvent(db, GatewayLogEventInput{
			Category:   "PPOB",
			RRN:        req.RRN,
			BprID:      req.BprID,
			Layer:      "GATEWAY_IBPR",
			StepName:   "FINAL_RESPONSE",
			Direction:  "OUT",
			Status:     "FAILED",
			Code:       "E97",
			Message:    "Invalid CMS validation response",
			Response:   res,
			DurationMS: durationMS,
			EventOrder: 90,
		})

		return res, nil
	}

	dataCore := mapCMSDataToCOREPayload(cmsData)

	rawCorePayload, _ := json.Marshal(dataCore)
	log.Printf("[SERVICE][PPOB][CORE_PAYLOAD] %s", string(rawCorePayload))

	_ = addGatewayLogEvent(db, GatewayLogEventInput{
		Category:   "PPOB",
		RRN:        req.RRN,
		BprID:      req.BprID,
		Layer:      "CORE",
		StepName:   "CALL_CORE_PPOB",
		Direction:  "OUT",
		Status:     "PENDING",
		Message:    "Gateway IBPR mengirim transaksi PPOB ke Core",
		Request:    dataCore,
		EventOrder: 40,
	})

	coreStartedAt := time.Now()
	coreRes, err := connectCOREPPOB(req.URLCore, dataCore)
	coreDurationMS := time.Since(coreStartedAt).Milliseconds()

	if err != nil {
		durationMS := time.Since(startedAt).Milliseconds()

		_ = addGatewayLogEvent(db, GatewayLogEventInput{
			Category:   "PPOB",
			RRN:        req.RRN,
			BprID:      req.BprID,
			Layer:      "CORE",
			StepName:   "CORE_PPOB_RESPONSE",
			Direction:  "IN",
			Status:     "FAILED",
			Message:    err.Error(),
			DurationMS: coreDurationMS,
			EventOrder: 50,
		})

		_ = addGatewayLogEvent(db, GatewayLogEventInput{
			Category:   "PPOB",
			RRN:        req.RRN,
			BprID:      req.BprID,
			Layer:      "GATEWAY_IBPR",
			StepName:   "FINAL_RESPONSE",
			Direction:  "OUT",
			Status:     "FAILED",
			Message:    err.Error(),
			DurationMS: durationMS,
			EventOrder: 90,
		})

		return nil, err
	}

	coreCode := getGatewayMapString(coreRes, "code")
	coreMessage := getGatewayMapString(coreRes, "message")
	coreStatus := gatewayStatusFromCode(coreCode)
	durationMS := time.Since(startedAt).Milliseconds()

	_ = addGatewayLogEvent(db, GatewayLogEventInput{
		Category:   "PPOB",
		RRN:        req.RRN,
		BprID:      req.BprID,
		Layer:      "CORE",
		StepName:   "CORE_PPOB_RESPONSE",
		Direction:  "IN",
		Status:     coreStatus,
		Code:       coreCode,
		Message:    coreMessage,
		Response:   coreRes,
		DurationMS: coreDurationMS,
		EventOrder: 50,
	})

	_ = addGatewayLogEvent(db, GatewayLogEventInput{
		Category:   "PPOB",
		RRN:        req.RRN,
		BprID:      req.BprID,
		Layer:      "GATEWAY_IBPR",
		StepName:   "FINAL_RESPONSE",
		Direction:  "OUT",
		Status:     coreStatus,
		Code:       coreCode,
		Message:    coreMessage,
		Response:   coreRes,
		DurationMS: durationMS,
		EventOrder: 90,
	})

	log.Printf("[SERVICE][PPOB][CORE_RESULT] %+v", coreRes)

	return coreRes, nil
}
