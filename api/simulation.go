package api

import (
	"traci-go/client"
	"traci-go/helpers"
	"traci-go/types"
)

type SimulationAPI struct {
	Client *client.Client
}

func (s *SimulationAPI) Step() error {

	cmd := types.TraCICommand{
		Identifier: client.CMD_SIMSTEP, // 举例：CMD_GETVERSION
		Contents:   helpers.GetTraCIBytesFromDouble(0),
	}
	msg := types.GetMessagesBytes([]types.TraCICommand{cmd})
	if _, err := s.Client.Conn.Write(msg); err != nil {
		return err
	}
	_, err := s.Client.ReadResponse()
	return err
}
