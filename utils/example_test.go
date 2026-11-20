package utils_test

import (
	"fmt"

	"osl.ifapme.be/utils"
)

func ExampleEnvOr() {
	getenv := func(key string) string {
		if key == "TICKETING_CONFIG" {
			return "/etc/ticketing.yaml"
		}
		return ""
	}

	fmt.Println(utils.EnvOr(getenv, "TICKETING_CONFIG", "config.yaml"))
	fmt.Println(utils.EnvOr(getenv, "OTHER", "config.yaml"))
	// Output:
	// /etc/ticketing.yaml
	// config.yaml
}
