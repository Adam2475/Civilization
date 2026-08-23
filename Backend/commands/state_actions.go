package commands

import (
	"backend/models"
	"time"
)

func Start(gl models.GameLoop) {
	ticker := time.NewTicker(gl.TickRate)
	go func() {
		for {
			select {
			case <-ticker.C:
				UpdatePhysics(gl)
				if gl.OnTickFunc != nil {
					gl.OnTickFunc()
				}
			case <-gl.StopChan:
				ticker.Stop()
				return
			}
		}
	}()
}
