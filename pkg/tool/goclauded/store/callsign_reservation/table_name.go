package callsign_reservation

import "github.com/funtimecoding/soil/pkg/tool/goclauded/constant"

func (Reservation) TableName() string {
	return constant.CallsignReservationTable
}
