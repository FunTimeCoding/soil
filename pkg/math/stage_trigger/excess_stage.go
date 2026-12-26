package stage_trigger

type ExcessStage struct {
	full     float64
	percent  float64
	function func()
}
