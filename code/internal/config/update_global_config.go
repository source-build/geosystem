package config

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/goccy/go-json"
	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"go.uber.org/zap"
)

func UpdateGlobalConfig(key string, obj interface{}) error {
	k := fmt.Sprintf("/%s/config/global.json", os.Getenv("NAMESPACE"))
	response, err := fit.EtcdV3Client.Get(context.Background(), k)
	if err != nil {
		flog.Error("update global config fail", zap.Error(err))
		return err
	}

	if response.Count == 0 {
		flog.Error("update global config fail", zap.Error(err))
		return nil
	}

	var mp map[string]interface{}
	for _, v := range response.Kvs {
		var values interface{}
		err = json.Unmarshal(v.Value, &values)
		if err != nil {
			return err
		}

		mpSource, ok := values.(map[string]interface{})
		if !ok {
			return errors.New("json unmarshal error")
		}

		mp = mpSource
		break
	}

	if mp == nil {
		return nil
	}

	mp[key] = obj

	str, err := json.Marshal(mp)
	if err != nil {
		return err
	}

	_, err = fit.EtcdV3Client.Put(context.Background(), k, string(str))
	if err != nil {
		log.Println("failed to initialize createEtcdGlobalConfig, err:", err)
	}

	return nil
}
