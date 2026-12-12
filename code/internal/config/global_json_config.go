package config

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
)

func InitGlobalJsonConfig(noWatch ...bool) error {
	key := fmt.Sprintf("/%s/config/global.json", os.Getenv("NAMESPACE"))
	res, err := fit.EtcdV3Client.Get(context.Background(), key)
	if err != nil {
		return err
	}

	if res.Count == 0 {
		return fmt.Errorf("unable to find system global configuration file,please ensure that initialization has been performed")
	}

	err = viper.AddRemoteProvider("etcd3", strings.Join(viper.GetStringSlice("etcd.addrs"), ";"), fmt.Sprintf("/%s/config/global.json", os.Getenv("NAMESPACE")))
	if err != nil {
		return err
	}

	viper.SetConfigType("json")
	err = viper.ReadRemoteConfig()
	if err != nil {
		return err
	}

	skipWatch := len(noWatch) > 0 && noWatch[0]
	if !skipWatch {
		go func() {
			for {
				time.Sleep(time.Second * 5)
				err = viper.WatchRemoteConfig()
				if err != nil {
					log.Printf("unable to read remote config: %v", err)
					continue
				}
			}
		}()
	}

	return nil
}
