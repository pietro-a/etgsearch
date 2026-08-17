package config

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"

	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	ConfigDirName = "etgsearch"
)

type ConfigETG struct {
	AppID    int           `mapstructure:"app-id"`
	AppHash  string        `mapstructure:"app-hash"`
	AuthType auth.AuthType `mapstructure:"auth-type"`
}

var (
	cfg     *ConfigETG
	mu      sync.RWMutex
	initErr error
)

func ConfigPath() (string, error) {
	cfgPath, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}

	cfgPath = filepath.Join(cfgPath, ConfigDirName)
	if err := os.MkdirAll(cfgPath, 0755); err != nil {
		return "", err
	}

	return cfgPath, nil
}

func authDecodeHook(from reflect.Type, to reflect.Type, data any) (any, error) {
	if from.Kind() != reflect.String {
		return data, nil
	}

	if to != reflect.TypeOf(auth.AuthType(0)) {
		return data, nil
	}

	return auth.NewAuthType(data.(string))
}

func setupDefaults(v *viper.Viper) {
	v.SetDefault("app-id", 0)
	v.SetDefault("app-hash", "")
	v.SetDefault("auth-type", auth.QR)
}

func setupEnv(v *viper.Viper) {
	v.SetEnvPrefix("etg")
	v.AllowEmptyEnv(false)
	v.SetEnvKeyReplacer(strings.NewReplacer("-", "_", ".", "_"))
	v.AutomaticEnv()
}

func setupCfgFile(v *viper.Viper, flags *pflag.FlagSet) error {
	if flags != nil {
		configFile, err := flags.GetString("config")
		if err != nil {
			return err
		}

		if configFile != "" {
			v.SetConfigFile(configFile)
		}
	}

	if v.ConfigFileUsed() == "" {
		configPath, err := ConfigPath()
		if err != nil {
			return err
		}
		v.AddConfigPath(configPath)
		v.AddConfigPath(".")
	}

	if err := v.ReadInConfig(); err != nil {
		if _, ok := errors.AsType[viper.ConfigFileNotFoundError](err); !ok {
			return err
		}
	}

	return nil
}

func LoadConfig(flags *pflag.FlagSet) error {
	mu.Lock()
	defer mu.Unlock()

	if cfg != nil || initErr != nil {
		return initErr
	}

	v := viper.New()

	setupDefaults(v)
	setupEnv(v)

	if err := setupCfgFile(v, flags); err != nil {
		initErr = err
		return err
	}

	if flags != nil {
		if err := v.BindPFlag("app-id", flags.Lookup("app-id")); err != nil {
			initErr = err
			return err
		}

		if err := v.BindPFlag("app-hash", flags.Lookup("app-hash")); err != nil {
			initErr = err
			return err
		}

		if err := v.BindPFlag("auth-type", flags.Lookup("auth-type")); err != nil {
			initErr = err
			return err
		}
	}

	cfg = new(ConfigETG)
	if err := v.Unmarshal(cfg, viper.DecodeHook(authDecodeHook)); err != nil {
		initErr = err
		return err
	}

	return nil
}

func GetConfig() *ConfigETG {
	mu.RLock()
	defer mu.RUnlock()

	return cfg
}

func (c *ConfigETG) Validate() error {
	if c.AppID <= 0 {
		return etgerr.ErrInvalidAppId
	}

	if c.AppHash == "" {
		return etgerr.ErrAppHashNotSet
	}

	if c.AuthType == auth.UnknownAuth {
		return etgerr.ErrAuthNotSet
	}

	return nil
}
