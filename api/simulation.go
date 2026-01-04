package api

import (
	"traci-go/client"
	"traci-go/types"
)

type SimulationAPI struct {
	Client *client.Client
}

func (s *SimulationAPI) Step() error {

	cmd := types.TraCICommand{
		Identifier: client.CMD_SIMSTEP, // 举例：CMD_GETVERSION
		Contents:   nil,
	}
	msg := types.GetMessagesBytes([]types.TraCICommand{cmd})
	//cmd := client.BuildCommand(client.CMD_SIMSTEP, nil)
	//pkt := client.BuildMessage(cmd)
	if _, err := s.Client.Conn.Write(msg); err != nil {
		return err
	}
	_, err := s.Client.ReadResponse()
	return err
}
