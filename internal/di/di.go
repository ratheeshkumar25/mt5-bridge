package di

import (
	"log"

	"github.com/ratheeshkumar25/mt5-bridge/internal/config"
)

func Init() {

	//load config
	cnfg, err := config.LoadConfig()
	// log the config values to verify
	log.Printf("Config Loaded: %+v", cnfg)
	if err != nil {
		panic(err)
	}

}
