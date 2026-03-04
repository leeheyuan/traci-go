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
		Identifier: client.CMD_SIMSTEP,
		Contents:   helpers.GetTraCIBytesFromDouble(0),
	}
	msg := types.GetMessagesBytes([]types.TraCICommand{cmd})
	if _, err := s.Client.Conn.Write(msg); err != nil {
		return err
	}
	_, err := s.Client.ReadResponse()
	return err
}

func (s *SimulationAPI) StepVehicleAndLight() error {
	cmd := types.TraCICommand{
		Identifier: client.CMD_SIMSTEP,
		Contents:   helpers.GetTraCIBytesFromDouble(0),
	}

	cmd1 := types.TraCICommand{
		Identifier: client.CMD_GET_SIM_VARIABLE,
		Contents:   helpers.GetTraCIBytesFromDouble(0),
	}

	msg := types.GetMessagesBytes([]types.TraCICommand{cmd, cmd1})
	if _, err := s.Client.Conn.Write(msg); err != nil {
		return err
	}
	datas, err := s.Client.ReadResponse()
	for _, v := range datas {
		if v.Identifier == client.CMD_GET_SIM_VARIABLE {

		}

	}
	return err
}
