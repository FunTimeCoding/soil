package stage_trigger

type Stage struct {
	level    float64
	function func()
}
