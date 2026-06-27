package watchdog

import (
	"time"
)

func Start() {
	go func() {
		for {
			time.Sleep(10 * time.Second)
		}
	}()
}
