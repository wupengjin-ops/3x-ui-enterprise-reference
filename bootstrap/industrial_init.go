package bootstrap

import "github.com/mhsanaei/3x-ui/v3/service/watchdog"

func InitIndustrial() {
	watchdog.Start()
}
