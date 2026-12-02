package immunization

type Timing struct {
	Kind        string
	Recommended Duration
	Interval    Duration
	Every       Duration
	AfterDose   int
}

type Dose struct {
	VaccineCode string
	SeriesCode  string
	Label       string
	DoseNumber  int
	Timing      Timing
	LateAfter   *Duration
	MaxAge      *Duration
}
