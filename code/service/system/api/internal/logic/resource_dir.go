package logic

import (
	"time"

	"github.com/source-build/go-fit"
	"github.com/source-build/go-fit/flog"
	"github.com/source-build/go-fit/fres"
	"github.com/spf13/viper"
	sts "github.com/tencentyun/qcloud-cos-sts-sdk/go"
	"go.uber.org/zap"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/system/models"
)

type ResourceDirLogic struct {
	DB *gorm.DB
}

// QueryStaticResource 获取静态资源目录的临时访问密钥
func (l *ResourceDirLogic) QueryStaticResource(key, isDir string) (any, error) {
	var dict models.Dict
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("value").Where("`label` = ?", key).Take(&dict))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "key对应的目录不存在")
	}

	dirPath := dict.Value
	if isDir != "" {
		return fres.OkResp(fres.StatusOK, "操作成功", fit.H{
			"bucket": viper.GetString("storage.cos.bucket"),
			"region": viper.GetString("storage.cos.region"),
			"key":    dirPath,
		})
	}

	c := sts.NewClient(viper.GetString("storage.cos.secret_id"), viper.GetString("storage.cos.secret_key"), nil)

	opt := &sts.CredentialOptions{
		DurationSeconds: int64((time.Minute * 10).Seconds()),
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
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.OkResp(fres.StatusOK, "操作成功", fit.H{
		"credential": res,
		"bucket":     viper.GetString("storage.cos.bucket"),
		"region":     viper.GetString("storage.cos.region"),
		"key":        dirPath,
	})
}

// QueryStaticResourceUpload 获取静态资源目录上传文件的临时密钥（非超级管理员调用，仅可上传，不允许删除）
func (l *ResourceDirLogic) QueryStaticResourceUpload(key, isDir string) (any, error) {
	var dict models.Dict
	tx, err := fit.HandleGormQueryErrorFromTx(l.DB.Select("value").Where("`label` = ?", key).Take(&dict))
	if err != nil {
		flog.Error("", zap.Error(err))
		return fres.InternalErrResp(fres.StatusInternalErr, "操作失败")
	}

	if tx.RowsAffected == 0 {
		return fres.ClientErrResp(fres.StatusClientErr, "key对应的目录不存在")
	}

	dirPath := dict.Value
	if isDir != "" {
		return fres.OkResp(fres.StatusOK, "操作成功", fit.H{
			"bucket": viper.GetString("storage.cos.bucket"),
			"region": viper.GetString("storage.cos.region"),
			"key":    dirPath,
		})
	}

	c := sts.NewClient(viper.GetString("storage.cos.secret_id"), viper.GetString("storage.cos.secret_key"), nil)

	opt := &sts.CredentialOptions{
		DurationSeconds: int64((time.Minute * 10).Seconds()),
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
		return fres.InternalErrResp(fres.StatusInternalErr, err.Error())
	}

	return fres.OkResp(fres.StatusOK, "操作成功", fit.H{
		"credential": res,
		"bucket":     viper.GetString("storage.cos.bucket"),
		"region":     viper.GetString("storage.cos.region"),
		"key":        dirPath,
	})
}
