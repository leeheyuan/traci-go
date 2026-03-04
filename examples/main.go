package main

import (
	"fmt"
	"time"
	"traci-go/api"
	"traci-go/client"
)

// sumo -c D:/sumo/tools/game/A10KW.sumocfg --remote-port 8813
func main() {
	/*var abc int = 0
	dcf := []int{0, 1, 2}
	if abc > 0 {

	}*/

	c, err := client.NewClient("127.0.0.1:8813")
	if err != nil {
		panic(err)
	}
	defer c.Close()

	sim := api.SimulationAPI{Client: c}

	for i := 0; i < 3; i++ {
		sim.StepVehicleAndLight()
		fmt.Println("simulation step", i)
		time.Sleep(300 * time.Millisecond)
	}
}
