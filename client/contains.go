package client

const (
	// Commands (partial)
	CMD_SIMSTEP              byte = 0x02
	CMD_GET_SIM_VARIABLE     byte = 0xA0
	CMD_GET_VEHICLE_VARIABLE byte = 0xA4
	CMD_GET_LANE_VARIABLE    byte = 0xA3
	CMD_GET_TLS_VARIABLE     byte = 0xA2

	// Types
	TYPE_INTEGER  byte = 0x09
	TYPE_DOUBLE   byte = 0x0B
	TYPE_STRING   byte = 0x0C
	TYPE_COMPOUND byte = 0x0F
)
