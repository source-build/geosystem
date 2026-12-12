package refinement

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/components/tool/utils"
	"github.com/source-build/go-fit"
	"golang.org/x/net/html"
	"sourcebuild.cn/code/microservices/internal/sitecontent"
	"sourcebuild.cn/code/microservices/sitebuilder/models"
)

type toolInputError struct{ message string }

func (e *toolInputError) Error() string { return e.message }

func inputError(format string, args ...any) error {
	return &toolInputError{message: fmt.Sprintf(format, args...)}
}

type recoverableTool struct {
	tool.InvokableTool
	runner *Runner
}

func (t *recoverableTool) InvokableRun(ctx context.Context, arguments string, opts ...tool.Option) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if t.runner.toolFailureCount >= maxToolCorrections {
		return "", fmt.Errorf("工具多次修正后仍无法完成：%s", t.runner.lastToolError)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal([]byte(arguments), &object); err != nil || object == nil {
		return t.runner.toolFeedback(inputError("参数必须为完整 JSON 对象；请缩小为局部修改并正确转义字符串")), nil
	}
	info, err := t.Info(ctx)
	if err != nil {
		return "", err
	}
	if info.ParamsOneOf != nil {
		parameters, err := info.ParamsOneOf.ToJSONSchema()
		if err != nil {
			return "", err
		}
		for _, name := range parameters.Required {
			value, exists := object[name]
			if !exists || string(bytes.TrimSpace(value)) == "null" {
				return t.runner.toolFeedback(inputError("缺少必填参数 %s", name)), nil
			}
		}
	}
	value, err := t.InvokableTool.InvokableRun(ctx, arguments, opts...)
	if err == nil {
		return value, nil
	}
	if ctx.Err() != nil {
		return "", ctx.Err()
	}
	var invalid *toolInputError
	if errors.As(err, &invalid) {
		return t.runner.toolFeedback(invalid), nil
	}
	if strings.HasPrefix(err.Error(), "[LocalFunc] failed to unmarshal arguments") {
		return t.runner.toolFeedback(inputError("参数字段类型不正确；请按工具声明提交 JSON，字符串内容需正确转义")), nil
	}
	return "", err
}

func (r *Runner) toolFeedback(err error) string {
	r.lastToolError = truncateRunes(err.Error(), 300)
	r.toolFailureCount++
	r.debugf("工具输入失败：%s", r.lastToolError)
	if r.toolFailureCount > maxToolCorrections {
		return "工具执行失败：连续纠错次数已达上限，请停止并说明未完成原因"
	}
	return "工具执行失败：" + r.lastToolError + "；请修正参数后继续，优先使用 replace_page_fragment，不要原样重试"
}

func (r *Runner) tools(ctx context.Context) ([]tool.BaseTool, error) {
	type pageArg struct {
		PageID string `json:"page_id" jsonschema:"description=当前会话页面ID,required"`
	}
	type readArg struct {
		PageID   string `json:"page_id" jsonschema:"description=当前会话页面ID,required"`
		Contains string `json:"contains,omitempty" jsonschema:"description=可选的唯一原文片段。填写时返回该片段及前后上下文，不填返回完整页面"`
	}
	type editArg struct {
		PageID string `json:"page_id" jsonschema:"description=当前会话页面ID,required"`
		HTML   string `json:"html" jsonschema:"description=完整HTML文档或按工具说明提交的HTML片段,required"`
	}
	type replaceArg struct {
		PageID  string `json:"page_id" jsonschema:"description=当前会话页面ID,required"`
		OldHTML string `json:"old_html" jsonschema:"description=从最新read_page复制的非空唯一原文片段，需逐字匹配,required"`
		NewHTML string `json:"new_html" jsonschema:"description=替换后的HTML片段。可为空以删除；插入时保留原文并追加新内容,required"`
	}
	var result []tool.BaseTool
	var firstErr error
	add := func(t tool.InvokableTool, err error) {
		if firstErr != nil {
			return
		}
		if err != nil {
			firstErr = err
			return
		}
		result = append(result, &recoverableTool{InvokableTool: t, runner: r})
	}

	add(utils.InferTool("list_pages", "列出可修改页面、路径与必须保留的模块锚点", func(ctx context.Context, _ struct{}) (string, error) {
		items := make([]map[string]any, 0, len(r.Pages))
		for _, p := range r.Pages {
			anchors, err := r.pageAnchors(p.PageID)
			if err != nil {
				return "", err
			}
			items = append(items, map[string]any{"page_id": p.PageID, "storage_path": p.StoragePath, "required_anchor_ids": anchors})
		}
		data, err := json.Marshal(items)
		return string(data), err
	}))

	add(utils.InferTool("read_page", "读取最新候选HTML及必需锚点；局部修改只需读取相关原文，不必重写整页", func(ctx context.Context, arg readArg) (string, error) {
		value, err := r.currentHTML(ctx, arg.PageID)
		if err != nil {
			return "", err
		}
		anchors, err := r.pageAnchors(arg.PageID)
		if err != nil {
			return "", err
		}
		partial := false
		if arg.Contains != "" {
			if strings.Count(value, arg.Contains) != 1 {
				return "", inputError("contains 必须在当前页面中唯一匹配，请读取整页查找原文")
			}
			position := strings.Index(value, arg.Contains)
			start, end := position-2000, position+len(arg.Contains)+2000
			if start < 0 {
				start = 0
			}
			if end > len(value) {
				end = len(value)
			}
			for start > 0 && (value[start]&0xc0) == 0x80 {
				start--
			}
			for end < len(value) && (value[end]&0xc0) == 0x80 {
				end++
			}
			value = value[start:end]
			partial = true
		}
		r.logOnce("read:"+arg.PageID, "已读取页面 %s", arg.PageID)
		data, err := json.Marshal(map[string]any{"page_id": arg.PageID, "required_anchor_ids": anchors, "partial": partial, "html": value})
		return string(data), err
	}))

	add(utils.InferTool("read_draft", "读取冻结的站点结构与文案草稿", func(ctx context.Context, _ struct{}) (string, error) {
		if len(r.Revision.SiteSpec) > maxPageBytes {
			return "", inputError("草稿超过读取保护，请通过 list_pages 和 read_page 读取相关页面")
		}
		return r.Revision.SiteSpec, nil
	}))
	add(utils.InferTool("read_dynamic", "读取冻结动态模块配置与脚本请求协议", func(ctx context.Context, _ struct{}) (string, error) {
		data, err := json.Marshal(map[string]any{"dynamic_data": r.Dynamic, "script_api": sitecontent.ScriptContract})
		return string(data), err
	}))
	add(utils.InferTool("read_page_script", "读取当前页面的独立动态脚本", func(ctx context.Context, arg pageArg) (string, error) {
		value, err := r.currentScript(ctx, arg.PageID)
		if err != nil {
			return "", err
		}
		data, err := json.Marshal(map[string]any{"page_id": arg.PageID, "javascript": value, "script_api": sitecontent.ScriptContract})
		return string(data), err
	}))
	type scriptArg struct {
		PageID     string `json:"page_id" jsonschema:"description=当前会话页面ID,required"`
		Javascript string `json:"javascript" jsonschema:"description=完整JavaScript脚本，空字符串表示清空，动态模块存在时不可清空,required"`
	}
	add(utils.InferTool("edit_page_script", "校验并保存独立页面脚本，不向HTML中插入script", func(ctx context.Context, arg scriptArg) (string, error) {
		return r.saveScript(ctx, arg.PageID, arg.Javascript)
	}))
	add(utils.InferTool("read_knowledge", "读取本会话授权知识库，不编造客户事实或数据", func(ctx context.Context, _ struct{}) (string, error) {
		if len(r.Session.KnowledgeSnapshot) > maxPageBytes {
			return "", inputError("知识库超过读取保护，请依据当前页面内容修改，不编造事实")
		}
		return r.Session.KnowledgeSnapshot, nil
	}))

	add(utils.InferTool("replace_page_fragment", "首选编辑工具：用唯一原文片段替换局部HTML，可丰富内容、插入卡片或调整样式，无需输出整页", func(ctx context.Context, arg replaceArg) (string, error) {
		if arg.OldHTML == "" {
			return "", inputError("old_html 不能为空，请复制页面中的唯一原文")
		}
		if arg.OldHTML == arg.NewHTML {
			return "", inputError("替换前后内容相同，尚未产生修改")
		}
		if r.editBuffers[arg.PageID] != nil {
			return "", inputError("该页面有未完成分块，请先 finish_page_edit 或 cancel_page_edit")
		}
		value, err := r.currentHTML(ctx, arg.PageID)
		if err != nil {
			return "", err
		}
		count := strings.Count(value, arg.OldHTML)
		if count != 1 {
			return "", inputError("old_html 匹配 %d 次，必须唯一；页面可能已更新，请重新读取相关原文并扩大匹配片段", count)
		}
		r.logOnce("edit:"+arg.PageID, "正在修改页面 %s", arg.PageID)
		return r.savePage(ctx, arg.PageID, strings.Replace(value, arg.OldHTML, arg.NewHTML, 1))
	}))

	add(utils.InferTool("edit_page", "提交完整HTML，仅在大范围修改确实需要重写整页时使用；小改动请用 replace_page_fragment", func(ctx context.Context, arg editArg) (string, error) {
		r.logOnce("edit:"+arg.PageID, "正在修改页面 %s", arg.PageID)
		result, err := r.savePage(ctx, arg.PageID, arg.HTML)
		if err == nil {
			delete(r.editBuffers, arg.PageID)
		}
		return result, err
	}))

	add(utils.InferTool("begin_page_edit", "开始整页分块重写，完成后必须 finish_page_edit；重新调用会重置未保存缓冲", func(ctx context.Context, arg pageArg) (string, error) {
		if _, _, err := r.page(arg.PageID); err != nil {
			return "", err
		}
		r.editBuffers[arg.PageID] = &strings.Builder{}
		r.logOnce("edit:"+arg.PageID, "正在修改页面 %s", arg.PageID)
		return fmt.Sprintf("缓冲已开始，每块最多%d字节，按顺序append_page_html，最后finish_page_edit；局部修改可cancel后改用replace_page_fragment", maxAppendBytes), nil
	}))
	add(utils.InferTool("append_page_html", "按顺序追加HTML，每块最多16000字节，禁止重复追加已有内容", func(ctx context.Context, arg editArg) (string, error) {
		buffer := r.editBuffers[arg.PageID]
		if buffer == nil {
			return "", inputError("请先调用 begin_page_edit")
		}
		if len(arg.HTML) == 0 || len(arg.HTML) > maxAppendBytes {
			return "", inputError("单块需为1至%d字节，请拆分片段", maxAppendBytes)
		}
		if buffer.Len()+len(arg.HTML) > maxPageBytes {
			return "", inputError("累计HTML超过%d字节文档保护", maxPageBytes)
		}
		buffer.WriteString(arg.HTML)
		r.debugf("追加页面 %s，累计%d字节", arg.PageID, buffer.Len())
		tail := []rune(buffer.String())
		if len(tail) > 60 {
			tail = tail[len(tail)-60:]
		}
		return fmt.Sprintf("已追加，累计%d字节；结尾：%s", buffer.Len(), string(tail)), nil
	}))
	add(utils.InferTool("finish_page_edit", "校验完整缓冲并保存候选；失败时缓冲仍保留，可重新begin重写或cancel后局部修改", func(ctx context.Context, arg pageArg) (string, error) {
		buffer := r.editBuffers[arg.PageID]
		if buffer == nil {
			return "", inputError("该页面没有未保存的分块缓冲")
		}
		result, err := r.savePage(ctx, arg.PageID, buffer.String())
		if err == nil {
			delete(r.editBuffers, arg.PageID)
		}
		return result, err
	}))
	add(utils.InferTool("cancel_page_edit", "放弃该页面未保存的分块缓冲，不删除已保存候选；随后可改用局部编辑", func(ctx context.Context, arg pageArg) (string, error) {
		if _, _, err := r.page(arg.PageID); err != nil {
			return "", err
		}
		delete(r.editBuffers, arg.PageID)
		return "未保存缓冲已清除，已保存候选不受影响", nil
	}))
	return result, firstErr
}

func (r *Runner) pageAnchors(pageID string) ([]string, error) {
	_, page, err := r.page(pageID)
	if err != nil {
		return nil, err
	}
	anchors := make([]string, 0, len(page.Blocks))
	for _, block := range page.Blocks {
		if block.Visible {
			anchors = append(anchors, block.ID)
		}
	}
	for _, module := range r.Dynamic.ModulesForPage(pageID) {
		if module.Visible {
			anchors = append(anchors, module.ID)
		}
	}
	return anchors, nil
}

func (r *Runner) currentHTML(ctx context.Context, pageID string) (string, error) {
	page, _, err := r.page(pageID)
	if err != nil {
		return "", err
	}
	if value, ok := r.initialHTML[pageID]; ok {
		if page.CandidateHTML != "" {
			return page.CandidateHTML, nil
		}
		return value, nil
	}
	value := page.CandidateHTML
	if value == "" {
		value, err = r.sourceHTML(ctx, page)
		if err != nil {
			return "", err
		}
	}
	r.initialHTML[pageID] = value
	return value, nil
}

func canonicalHTML(value string) (string, error) {
	root, err := html.Parse(strings.NewReader(value))
	if err != nil {
		return "", err
	}
	var out bytes.Buffer
	if err := html.Render(&out, root); err != nil {
		return "", err
	}
	return out.String(), nil
}

func (r *Runner) savePage(ctx context.Context, pageID, document string) (string, error) {
	page, draftPage, err := r.page(pageID)
	if err != nil {
		return "", err
	}
	if _, err := r.currentHTML(ctx, pageID); err != nil {
		return "", err
	}
	initial := r.initialHTML[pageID]
	value, err := r.validateHTML(document, draftPage)
	if err != nil {
		var invalid *toolInputError
		if errors.As(err, &invalid) {
			r.logOnce("validation:"+pageID, "页面 %s 尚未通过保存校验，正在尝试修正", pageID)
		}
		return "", err
	}
	baseline, baselineErr := r.validateHTML(initial, draftPage)
	if baselineErr != nil {
		var invalid *toolInputError
		if !errors.As(baselineErr, &invalid) {
			return "", baselineErr
		}
		baseline, err = canonicalHTML(initial)
		if err != nil {
			return "", err
		}
	}
	changed := value != baseline
	if !changed && !r.changedPages[pageID] {
		return "", inputError("提交内容与本轮初始页面一致，尚未产生实际修改")
	}
	persisted := value
	if !changed {
		persisted = ""
		if r.initialCandidates[pageID] {
			persisted = initial
		}
	}
	updated := r.DB.WithContext(ctx).Model(&models.SiteRefinementPage{}).Where("id = ? AND session_id = ?", page.ID, r.Session.ID).Update("candidate_html", persisted)
	if err := fit.HandleGormQueryError(updated.Error); err != nil {
		return "", err
	}
	if updated.RowsAffected != 1 {
		return "", fmt.Errorf("候选页面保存失败，页面记录已变更")
	}
	page.CandidateHTML = persisted
	if changed {
		r.htmlChanged[pageID] = true
	} else {
		delete(r.htmlChanged, pageID)
	}
	r.refreshChangedPage(pageID)
	r.lastToolError = ""
	r.toolFailureCount = 0
	if !changed {
		r.logOnce("reverted:"+pageID, "页面 %s 已恢复本轮初始内容", pageID)
		return "已恢复本轮初始页面，此页面本轮修改已撤回，不代表优化完成。", nil
	}
	r.logOnce("saved:"+pageID, "已保存页面 %s 的候选，可供预览", pageID)
	return "候选已保存。后续修改必须以最新read_page原文为准；所有页面修改完成后再总结。", nil
}
