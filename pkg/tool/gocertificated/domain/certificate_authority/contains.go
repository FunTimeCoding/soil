package certificate_authority

import "net"

func contains(
	outer *net.IPNet,
	inner *net.IPNet,
) bool {
	outerSize, outerBit := outer.Mask.Size()
	innerSize, innerBit := inner.Mask.Size()

	return outerBit == innerBit &&
		outerSize <= innerSize &&
		outer.Contains(inner.IP)
}
