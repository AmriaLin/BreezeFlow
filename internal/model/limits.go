package model

// Default action payload ceilings. Media actions arrive as base64 text, so the
// default must cover more than one chat line while staying bounded.
const (
	DefaultHTTPMaxBodyBytes  int64 = 128 << 20
	DefaultWSMaxPayloadBytes int64 = 128 << 20
)
