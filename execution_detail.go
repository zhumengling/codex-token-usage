package main

type usageMeasurement struct {
	Name  string   `json:"name"`
	Value *float64 `json:"value"`
	Unit  string   `json:"unit,omitempty"`
}

type executionDetail struct {
	SessionRef      string             `json:"session_ref,omitempty"`
	CredentialRef   string             `json:"credential_ref,omitempty"`
	UpstreamCode    string             `json:"upstream_code,omitempty"`
	RoutedModel     string             `json:"routed_model,omitempty"`
	ResponseModel   string             `json:"response_model,omitempty"`
	RequestedTier   string             `json:"requested_tier,omitempty"`
	OutboundTier    string             `json:"outbound_tier,omitempty"`
	ResponseTier    string             `json:"response_tier,omitempty"`
	Alias           string             `json:"alias,omitempty"`
	Stream          bool               `json:"stream,omitempty"`
	AfterFirstToken bool               `json:"after_first_token,omitempty"`
	Measurements    []usageMeasurement `json:"measurements,omitempty"`
}

func executionDetailFor(rec usageRecord) executionDetail {
	return executionDetail{RoutedModel: rec.Model, ResponseModel: rec.ResponseModel, Alias: rec.Alias,
		RequestedTier: rec.ServiceTier, OutboundTier: rec.EffectiveServiceTier, ResponseTier: rec.ResponseServiceTier,
		Stream: rec.Stream, AfterFirstToken: rec.Failed && rec.Stream && rec.TTFT > 0, Measurements: rec.Detail.Measurements}
}

func recentFailureFilter(category string) string {
	switch category {
	case "cancelled":
		return " AND status_code=499"
	case "unknown":
		return " AND failed=1 AND status_code=0"
	case "legacy_599":
		return " AND status_code=599 AND c.event_id IS NULL"
	case "5xx":
		return " AND status_code BETWEEN 500 AND 599 AND (status_code<>599 OR c.event_id IS NOT NULL)"
	case "after_first_token":
		return " AND json_extract(nullif(c.detail,''),'$.after_first_token')=1"
	}
	return ""
}
