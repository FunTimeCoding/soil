package face

type TickerSource interface {
	Ticker() Ticker
}
