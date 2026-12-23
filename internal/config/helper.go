package config

import "github.com/spf13/viper"

func bindKeys(v *viper.Viper, keys ...string) {
	for _, k := range keys {
		_ = v.BindEnv(k)
	}
}
