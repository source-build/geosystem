package fsdir

import (
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/spf13/viper"
	sts "github.com/tencentyun/qcloud-cos-sts-sdk/go"
	"go.uber.org/zap"
)

func GetUploadTempCredential(dirPath string, durationSeconds ...int64) (any, error) {
	var duration int64
	if len(durationSeconds) > 0 {
		duration = durationSeconds[0]
	} else {
		duration = int64((time.Minute * 10).Seconds())
	}

	c := sts.NewClient(viper.GetString("storage.cos.secret_id"), viper.GetString("storage.cos.secret_key"), nil)

	opt := &sts.CredentialOptions{
		DurationSeconds: duration,
		Region:          viper.GetString("storage.cos.region"),
		Policy: &sts.CredentialPolicy{
			Statement: []sts.CredentialPolicyStatement{
				{
					Action: []string{
						"name/cos:PostObject",
						"name/cos:PutObject",
						"name/cos:InitiateMultipartUpload",
						"name/cos:ListMultipartUploads",
						"name/cos:ListParts",
						"name/cos:UploadPart",
						"name/cos:CompleteMultipartUpload",
					},
					Effect: "allow",
					Resource: []string{
						"qcs::cos:" + viper.GetString("storage.cos.region") + ":uid/" + viper.GetString("storage.cos.appid") + ":" + viper.GetString("storage.cos.bucket") + "/" + dirPath + "/*",
					},
				},
			},
		},
	}

	res, err := c.GetCredential(opt)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return fit.H{
		"credential": res,
		"bucket":     viper.GetString("storage.cos.bucket"),
		"region":     viper.GetString("storage.cos.region"),
		"key":        dirPath,
	}, nil
}

func GetUploadTempCredentialFromUser(uid string, dirPath string, allowWildcard bool, durationSeconds ...int64) (any, error) {
	var duration int64
	if len(durationSeconds) > 0 {
		duration = durationSeconds[0]
	} else {
		duration = int64((time.Minute * 10).Seconds())
	}

	c := sts.NewClient(viper.GetString("storage.cos.secret_id"), viper.GetString("storage.cos.secret_key"), nil)

	resource := "qcs::cos:" + viper.GetString("storage.cos.region") + ":uid/" + viper.GetString("storage.cos.appid") + ":" + viper.GetString("storage.cos.bucket") + "/" + dirPath + "/" + uid
	if allowWildcard {
		resource += "/*"
	}

	opt := &sts.CredentialOptions{
		DurationSeconds: duration,
		Region:          viper.GetString("storage.cos.region"),
		Policy: &sts.CredentialPolicy{
			Statement: []sts.CredentialPolicyStatement{
				{
					Action: []string{
						"name/cos:PostObject",
						"name/cos:PutObject",
						"name/cos:InitiateMultipartUpload",
						"name/cos:ListMultipartUploads",
						"name/cos:ListParts",
						"name/cos:UploadPart",
						"name/cos:CompleteMultipartUpload",
					},
					Effect: "allow",
					Resource: []string{
						resource,
					},
				},
			},
		},
	}

	res, err := c.GetCredential(opt)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return fit.H{
		"credential": res,
		"bucket":     viper.GetString("storage.cos.bucket"),
		"region":     viper.GetString("storage.cos.region"),
		"key":        dirPath,
	}, nil
}

func GetUploadAndDelTempCredential(dirPath string, durationSeconds ...int64) (any, error) {
	var duration int64
	if len(durationSeconds) > 0 {
		duration = durationSeconds[0]
	} else {
		duration = int64((time.Minute * 10).Seconds())
	}

	c := sts.NewClient(viper.GetString("storage.cos.secret_id"), viper.GetString("storage.cos.secret_key"), nil)

	opt := &sts.CredentialOptions{
		DurationSeconds: duration,
		Region:          viper.GetString("storage.cos.region"),
		Policy: &sts.CredentialPolicy{
			Statement: []sts.CredentialPolicyStatement{
				{
					Action: []string{
						"cos:DeleteObject",
						"name/cos:PostObject",
						"name/cos:PutObject",
						"name/cos:InitiateMultipartUpload",
						"name/cos:ListMultipartUploads",
						"name/cos:ListParts",
						"name/cos:UploadPart",
						"name/cos:CompleteMultipartUpload",
					},
					Effect: "allow",
					Resource: []string{
						"qcs::cos:" + viper.GetString("storage.cos.region") + ":uid/" + viper.GetString("storage.cos.appid") + ":" + viper.GetString("storage.cos.bucket") + "/" + dirPath + "/*",
					},
				},
			},
		},
	}

	res, err := c.GetCredential(opt)
	if err != nil {
		flog.Error("", zap.Error(err))
		return nil, err
	}

	return fit.H{
		"credential": res,
		"bucket":     viper.GetString("storage.cos.bucket"),
		"region":     viper.GetString("storage.cos.region"),
		"key":        dirPath,
	}, nil
}
