package milestone

type ObservationInput struct {
	Status string `json:"status" binding:"required,oneof=seen not_seen unobserved"`
}

type Milestone struct {
	ID       string `json:"id"`
	AgeFrom  int    `json:"age_from"`
	AgeUntil int    `json:"age_until"`
	Label    string `json:"label"`
	Status   string `json:"status"`
}
