package api

import (
	"os"

	"github.com/source-build/go-fit/fapi"
	"github.com/spf13/viper"
	"go.etcd.io/etcd/client/v3"
)

var Client *fapi.Client

func InitFapiClient() (err error) {
	Client, err = fapi.NewClient(fapi.Options{
		EtcdConfig: clientv3.Config{
			Endpoints: viper.GetStringSlice("etcd.addrs"),
		},
		Namespace:           os.Getenv("NAMESPACE"),
		DefaultBalancerType: fapi.RoundRobin,
	})
	if err != nil {
		return err
	}

	return nil
}
