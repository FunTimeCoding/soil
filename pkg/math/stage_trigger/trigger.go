package stage_trigger

type Trigger struct {
	highestKnown        float64
	RisingReachStages   []Stage
	FallingCrossStages  []Stage
	FallingReachStages  []Stage
	RisingCrossStages   []Stage
	ExcessStepStages    []ExcessStage
	ExceedStages        []Stage
	SteadyLessStages    []Stage
	SteadyEqualStages   []Stage
	SteadyGreaterStages []Stage
}
