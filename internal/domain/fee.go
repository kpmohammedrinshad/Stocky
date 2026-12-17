package domain

type FeeBreakdown struct {
	Brokerage float64 `json:"brokerage"`
	STT       float64 `json:"stt"`
	GST       float64 `json:"gst"`
	TotalFees float64 `json:"total_fees"`
}
