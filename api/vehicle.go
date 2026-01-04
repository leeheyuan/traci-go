package api

import (
	"bytes"
	"traci-go/client"
)

type VehicleAPI struct {
	Client *client.Client
}

func (v *VehicleAPI) GetSpeed(id string) error {
	buf := bytes.NewBuffer(nil)
	client.WriteString(buf, id)
	pkt := client.BuildCommand(client.CMD_GET_VEHICLE_VARIABLE, buf.Bytes())
	_, err := v.Client.Conn.Write(pkt)
	if err != nil {
		return err
	}
	_, err = v.Client.ReadResponse()
	return err
}
