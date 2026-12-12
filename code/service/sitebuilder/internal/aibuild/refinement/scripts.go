package refinement

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/source-build/go-fit"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"sourcebuild.cn/code/microservices/internal/oss"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

func (r *Runner) currentScript(ctx context.Context, pageID string) (string, error) {
	page, _, err := r.page(pageID)
	if err != nil {
		return "", err
	}
	if initial, ok := r.initialJS[pageID]; ok {
		if page.CandidateJSSet {
			return page.CandidateJS, nil
		}
		return initial, nil
	}
	value := page.CandidateJS
	if !page.CandidateJSSet {
		value, err = ReadSourceScript(ctx, r.DB, r.Session, *page)
		if err != nil {
			return "", err
		}
	}
	r.initialJS[pageID] = value
	return value, nil
}

func ReadSourceScript(ctx context.Context, db *gorm.DB, session models.SiteRefinementSession, page models.SiteRefinementPage) (string, error) {
	if page.SourceJSKey == "" {
		if page.SourceJSChecksum != "" {
			return "", fmt.Errorf("源脚本元数据不完整")
		}
		return "", nil
	}
	prefix, err := BaselineObjectPrefix(ctx, db, session)
	if err != nil {
		return "", err
	}
	key := prefix + sitecontent.ScriptStoragePath(page.PageID)
	if page.SourceJSKey != key || page.SourceJSChecksum == "" {
		return "", fmt.Errorf("源脚本不属于基线页面")
	}
	obj, err := oss.Client.GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String(viper.GetString("storage.s3.bucket")), Key: aws.String(key)})
	if err != nil {
		return "", err
	}
	defer obj.Body.Close()
	data, err := io.ReadAll(io.LimitReader(obj.Body, sitecontent.MaxScriptBytes+1))
	if err != nil {
		return "", err
	}
	if len(data) > sitecontent.MaxScriptBytes {
		return "", fmt.Errorf("源脚本超过读取限制")
	}
	sum := sha256.Sum256(data)
	if !strings.EqualFold(hex.EncodeToString(sum[:]), page.SourceJSChecksum) {
		return "", fmt.Errorf("源脚本校验失败")
	}
	return string(data), nil
}

func (r *Runner) saveScript(ctx context.Context, pageID, source string) (string, error) {
	page, draft, err := r.page(pageID)
	if err != nil {
		return "", err
	}
	if _, err := r.currentScript(ctx, pageID); err != nil {
		return "", err
	}
	if err := sitecontent.ValidateScript(source, sitecontent.VisibleModuleIDs(r.Dynamic.ModulesForPage(pageID))); err != nil {
		return "", inputError("%s", err.Error())
	}
	document, err := r.currentHTML(ctx, pageID)
	if err != nil {
		return "", err
	}
	if _, err := r.validateHTML(document, draft); err != nil {
		return "", err
	}
	changed := source != r.initialJS[pageID]
	if !changed && !r.jsChanged[pageID] {
		return "", inputError("脚本与本轮初始内容相同，尚未产生修改")
	}
	set := changed || r.initialJSSet[pageID]
	persisted := source
	if !set {
		persisted = ""
	}
	result := r.DB.WithContext(ctx).Model(&models.SiteRefinementPage{}).Where("id = ? AND session_id = ?", page.ID, r.Session.ID).Updates(map[string]any{"candidate_js": persisted, "candidate_js_set": set})
	if err := fit.HandleGormQueryError(result.Error); err != nil {
		return "", err
	}
	if result.RowsAffected != 1 {
		return "", fmt.Errorf("脚本候选记录已变更")
	}
	page.CandidateJS, page.CandidateJSSet = persisted, set
	if changed {
		r.jsChanged[pageID] = true
	} else {
		delete(r.jsChanged, pageID)
	}
	r.refreshChangedPage(pageID)
	r.lastToolError, r.toolFailureCount = "", 0
	if !changed {
		return "已恢复本轮初始脚本，脚本修改已撤回。", nil
	}
	r.logOnce("script-saved:"+pageID, "已保存页面 %s 的脚本候选", pageID)
	return "已校验并保存独立脚本候选，可预览后确认。", nil
}

func (r *Runner) refreshChangedPage(pageID string) {
	if r.htmlChanged[pageID] || r.jsChanged[pageID] {
		r.changedPages[pageID] = true
	} else {
		delete(r.changedPages, pageID)
	}
}

func ValidateCandidates(ctx context.Context, db *gorm.DB, session models.SiteRefinementSession) error {
	r := &Runner{DB: db, Session: session, initialHTML: map[string]string{}, initialJS: map[string]string{}}
	if err := r.load(ctx); err != nil {
		return err
	}
	for _, page := range r.Pages {
		modules := r.Dynamic.ModulesForPage(page.PageID)
		if page.CandidateHTML != "" || page.CandidateJSSet || len(sitecontent.VisibleModuleIDs(modules)) > 0 {
			document, err := r.currentHTML(ctx, page.PageID)
			if err != nil {
				return err
			}
			_, draft, err := r.page(page.PageID)
			if err != nil {
				return err
			}
			if _, err := r.validateHTML(document, draft); err != nil {
				return err
			}
		}
		source, err := r.currentScript(ctx, page.PageID)
		if err != nil {
			return err
		}
		if err := sitecontent.ValidateScript(source, sitecontent.VisibleModuleIDs(modules)); err != nil {
			return err
		}
	}
	return nil
}
