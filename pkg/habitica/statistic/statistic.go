package statistic

type Statistic struct {
	HP           float64 `json:"hp"`
	MP           float64 `json:"mp"`
	XP           float64 `json:"exp"`
	GP           float64 `json:"gp"`
	Level        int     `json:"lvl"`
	Class        string  `json:"class"`
	Points       int     `json:"points"`
	Strength     int     `json:"str"`
	Constitution int     `json:"con"`
	Intelligence int     `json:"int"`
	Perception   int     `json:"per"`
}
