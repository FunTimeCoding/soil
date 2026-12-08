package response

type BottleFiles struct {
	Arm64Sequoia  BottleFile `json:"arm64_sequoia"`
	Arm64Sonoma   BottleFile `json:"arm64_sonoma"`
	Arm64Ventura  BottleFile `json:"arm64_ventura"`
	Sonoma        BottleFile `json:"sonoma"`
	Ventura       BottleFile `json:"ventura"`
	Arm64Linux    BottleFile `json:"arm64_linux"`
	X8664Linux    BottleFile `json:"x86_64_linux"`
	All           BottleFile `json:"all"`
	Arm64Monterey BottleFile `json:"arm64_monterey"`
	Arm64BigSur   BottleFile `json:"arm64_big_sur"`
	Monterey      BottleFile `json:"monterey"`
	BigSur        BottleFile `json:"big_sur"`
	Catalina      BottleFile `json:"catalina"`
	Arm64Tahoe    BottleFile `json:"arm64_tahoe"`
	Sequoia       BottleFile `json:"sequoia"`
	Mojave        BottleFile `json:"mojave"`
	HighSierra    BottleFile `json:"high_sierra"`
	Sierra        BottleFile `json:"sierra"`
	ElCapitan     BottleFile `json:"el_capitan"`
}
