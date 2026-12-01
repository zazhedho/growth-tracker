package measurement

type SaveInput struct {
	MeasuredOn string   `json:"measured_on" binding:"required"`
	WeightKG   *float64 `json:"weight_kg"`
	LengthCM   *float64 `json:"length_cm"`
	HeadCM     *float64 `json:"head_cm"`
}
