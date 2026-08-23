package config

import (
	"errors"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"

	"github.com/go-viper/mapstructure/v2"
	"github.com/pietro-a/etgsearch/internal/auth"
	"github.com/pietro-a/etgsearch/pkg/etgerr"
	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

const (
	ConfigDirName = "etgsearch"

	DefaultMediaCacheTTL = 90 * 60
	DefaultMaxMediaSize  = 20 * 1024 * 1024

	DefaultServerSecure = false
	DefaultAuthTimeout  = 60 * 60
)

var (
	DefaultAddrPort = netip.MustParseAddrPort("0.0.0.0:8080")
)

type ConfigTelegram struct {
	AppID    int           `mapstructure:"app-id"`
	AppHash  string        `mapstructure:"app-hash"`
	AuthType auth.AuthType `mapstructure:"auth-type"`
}

type ConfigServer struct {
	AddrPort      netip.AddrPort `mapstructure:"addr"`
	Secure        bool           `mapstructure:"secure"`
	MediaCacheTTL uint           `mapstructure:"media-cache-ttl"`
	MaxMediaSize  uint64         `mapstructure:"max-media-size"`
	AuthTimeout   uint           `mapstructure:"auth-timeout"`
}

type ConfigETG struct {
	Telegram ConfigTelegram `mapstructure:"telegram"`
	Server   ConfigServer   `mapstructure:"server"`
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

	if to != reflect.TypeFor[auth.AuthType]() {
		return data, nil
	}

	return auth.NewAuthType(data.(string))
}

func addrDecodeHook(from reflect.Type, to reflect.Type, data any) (any, error) {
	if from.Kind() != reflect.String {
		return data, nil
	}

	if to != reflect.TypeFor[netip.AddrPort]() {
		return data, nil
	}

	return netip.ParseAddrPort(data.(string))
}

func setupDefaults(v *viper.Viper) {
	v.SetDefault("telegram.app-id", 0)
	v.SetDefault("telegram.app-hash", "")
	v.SetDefault("telegram.auth-type", auth.QR)

	v.SetDefault("server.addr", DefaultAddrPort)
	v.SetDefault("server.secure", DefaultServerSecure)
	v.SetDefault("server.media-cache-ttl", DefaultMediaCacheTTL)
	v.SetDefault("server.max-media-size", DefaultMaxMediaSize)
	v.SetDefault("server.auth-timeout", DefaultAuthTimeout)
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

func bindPFlag(v *viper.Viper, key, flagKey string, flags *pflag.FlagSet) error {
	if flags == nil {
		return nil
	}

	flag := flags.Lookup(flagKey)
	if flag == nil {
		return nil
	}
	return v.BindPFlag(key, flag)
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

	if err := bindPFlag(v, "telegram.app-id", "app-id", flags); err != nil {
		initErr = err
		return err
	}
	if err := bindPFlag(v, "telegram.app-hash", "app-hash", flags); err != nil {
		initErr = err
		return err
	}
	if err := bindPFlag(v, "telegram.auth-type", "auth-type", flags); err != nil {
		initErr = err
		return err
	}
	if err := bindPFlag(v, "server.addr", "addr", flags); err != nil {
		initErr = err
		return err
	}

	cfg = new(ConfigETG)
	if err := v.Unmarshal(
		cfg,
		viper.DecodeHook(
			mapstructure.ComposeDecodeHookFunc(
				authDecodeHook,
				addrDecodeHook,
			),
		),
	); err != nil {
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
	if c.Telegram.AppID <= 0 {
		return etgerr.ErrInvalidAppId
	}

	if c.Telegram.AppHash == "" {
		return etgerr.ErrAppHashNotSet
	}

	if c.Telegram.AuthType == auth.UnknownAuth {
		return etgerr.ErrAuthNotSet
	}

	return nil
}
