package api

import "traci-go/client"

type SimulationAPI struct {
	Client *client.Client
}

func (s *SimulationAPI) Step() error {
	pkt := client.BuildCommand(client.CMD_SIMSTEP, nil)
	if _, err := s.Client.Conn.Write(pkt); err != nil {
		return err
	}
	_, err := s.Client.ReadResponse()
	return err
}
