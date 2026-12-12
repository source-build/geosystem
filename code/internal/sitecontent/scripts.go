package sitecontent

import (
	"bytes"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"golang.org/x/net/html"
)

const MaxScriptBytes = 256 << 10

const ScriptContract = `动态模块代码独立写入 javascript 字段，HTML 中仍禁止 script 和事件属性。
使用浏览器支持的 JavaScript，可使用 let/const、箭头函数、async/await、模板字符串、对象状态和数组下标，不限制普通属性或DOM操作。
系统提供 api.get("当前模块ID", page)，返回 Promise；page 从1开始。动态内容通过该接口读取，以兼容公开站点和编辑器预览。
轮播响应 result 为 {total,page,page_size,rows:[{id,title,media_type,media_url,image_url,link_url}]}，media_type为image或video，media_url是对应素材地址，image_url仅供旧图片契约兼容；文章响应 result 为 {total,page,page_size,rows:[{id,title,summary,cover_url,url,published_at}]}。api.get 已返回 result，不需要再取 result。
轮播只请求第1页，rows包含分组内全部启用且有素材的内容，可图片与视频混排，不根据配置page_size截断。按实际rows数量适配：0项隐藏轮播内容，1项静态展示且隐藏切换按钮和指示点、不自动轮转，多项才启用切换、指示点和自动轮转；不得预设或写死数量。单项视频仍可手动播放。
按media_type创建img或video：图片用api.setImage(img,row.media_url)，视频用api.setVideo(video,row.media_url)，不得把视频地址传给setImage。setVideo已配置controls、静音、行内播放和仅预加载元数据，不自动播放。需要播放时调用api.playVideo(video)，返回Promise<boolean>，被浏览器拒绝会返回false，保留手动播放；暂停用api.pauseVideo(video)。切换离开视频前必须暂停，监听play暂停轮播计时，pause/ended后按当前可见项恢复计时，页面隐藏时停止轮转。视频加载失败显示可读提示。视频控件不能被跳转链接覆盖，跳转使用独立标题或按钮。
必须对每个可见模块调用 api.get，模块ID必须写字符串常量。AI负责DOM渲染、分页、轮播、loading/empty/error状态；不把运营内容写死进HTML。
推荐使用 textContent 设置文本，按交互需求组织DOM、对象和数组。图片、视频和链接优先使用 api.setImage、api.setVideo、api.setLink，以兼容公开站点和编辑器预览；交互状态、事件、定时器和属性访问使用标准JavaScript。
api.get遇版本失效会拒绝并提示刷新。失败用catch显示可读提示；正文不由列表脚本拼装，文章url跳转服务端完整HTML。`

func ScriptHash(source string) string {
	sum := sha256.Sum256([]byte(source))
	return "sha256-" + base64.StdEncoding.EncodeToString(sum[:])
}

func ValidateScript(source string, moduleIDs []string) error {
	if len(source) > MaxScriptBytes {
		return fmt.Errorf("页面脚本超过%d字节", MaxScriptBytes)
	}
	if strings.TrimSpace(source) == "" {
		if len(moduleIDs) > 0 {
			return fmt.Errorf("可见动态模块缺少请求与交互脚本")
		}
		return nil
	}
	if strings.ContainsRune(source, '\x00') {
		return fmt.Errorf("脚本不得包含空字符")
	}
	if strings.Contains(strings.ToLower(source), "</script") {
		return fmt.Errorf("脚本不得包含HTML脚本闭合标签")
	}
	return nil
}

func VisibleModuleIDs(modules []Module) []string {
	ids := make([]string, 0, len(modules))
	for _, m := range modules {
		if m.Visible {
			ids = append(ids, m.ID)
		}
	}
	return ids
}

func ValidateModuleHTML(document string, modules []Module, staticIDs ...string) error {
	root, err := html.Parse(strings.NewReader(document))
	if err != nil {
		return err
	}
	positions := map[string]int{}
	ends := map[string]int{}
	counts := map[string]int{}
	index := 0
	var visit func(*html.Node)
	visit = func(n *html.Node) {
		if n.Type == html.ElementNode {
			index++
			for _, a := range n.Attr {
				if a.Key == "id" {
					counts[a.Val]++
					positions[a.Val] = index
				}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			visit(c)
		}
		if n.Type == html.ElementNode {
			for _, a := range n.Attr {
				if a.Key == "id" {
					ends[a.Val] = index
				}
			}
		}
	}
	visit(root)
	firstStatic, lastStatic := 0, 0
	for _, id := range staticIDs {
		if counts[id] != 1 {
			return fmt.Errorf("静态模块锚点 %s 缺失或重复", id)
		}
		if firstStatic == 0 || positions[id] < firstStatic {
			firstStatic = positions[id]
		}
		if ends[id] > lastStatic {
			lastStatic = ends[id]
		}
	}
	last := map[string]int{}
	for _, m := range modules {
		if !m.Visible {
			continue
		}
		if counts[m.ID] != 1 {
			return fmt.Errorf("动态模块 %s 必须包含唯一根节点id", m.ID)
		}
		if firstStatic > 0 && m.Placement.Type == "page_start" && ends[m.ID] >= firstStatic {
			return fmt.Errorf("动态模块 %s 必须放在全部静态模块前", m.ID)
		}
		if lastStatic > 0 && m.Placement.Type == "page_end" && positions[m.ID] <= lastStatic {
			return fmt.Errorf("动态模块 %s 必须放在全部静态模块后", m.ID)
		}
		if m.Placement.BlockID != "" {
			if counts[m.Placement.BlockID] != 1 {
				return fmt.Errorf("动态模块定位锚点缺失")
			}
			if m.Placement.Type == "before_block" && ends[m.ID] >= positions[m.Placement.BlockID] {
				return fmt.Errorf("动态模块 %s 必须放在指定静态模块前", m.ID)
			}
			if m.Placement.Type == "after_block" && positions[m.ID] <= ends[m.Placement.BlockID] {
				return fmt.Errorf("动态模块 %s 必须放在指定静态模块后", m.ID)
			}
		}
		key := m.Placement.Type + ":" + m.Placement.BlockID
		if last[key] >= positions[m.ID] {
			return fmt.Errorf("同定位的动态模块顺序不正确")
		}
		last[key] = ends[m.ID]
	}
	return nil
}

func ProductionRuntime(revisionID uint, moduleIDs []string) string {
	ids, _ := json.Marshal(moduleIDs)
	return fmt.Sprintf(`(function(){"use strict";var modules=%s;var revision=%d;
function get(id,page){if(modules.indexOf(id)<0)return Promise.reject(new Error("模块不属于当前页面"));page=page||1;if(!Number.isInteger(page)||page<1||page>10000)return Promise.reject(new Error("分页参数不正确"));return fetch("/_site/api/modules/"+encodeURIComponent(id)+"/data?revision_id="+revision+"&page="+page,{credentials:"omit",cache:"no-store",redirect:"error"}).then(function(r){if(r.status===409){var e=new Error("站点已更新，请刷新页面");e.code="revision_expired";throw e;}if(!r.ok)throw new Error("内容暂时不可用");return r.json();}).then(function(v){if(v.code!==0)throw new Error(v.msg||"读取内容失败");return v.result;});}
%s
window.__siteAPI=Object.freeze({get:get,setImage:setImage,setVideo:setVideo,playVideo:playVideo,pauseVideo:pauseVideo,setLink:setLink});})();`, string(ids), revisionID, runtimeURLHelpers+videoURLHelpers)
}

const runtimeURLHelpers = `function checkedURL(value,image){if(typeof value!=="string"||!value)return "";var u=new URL(value,location.href);if(u.protocol!=="http:"&&u.protocol!=="https:")throw new Error("内容链接不安全");if(u.username||u.password)throw new Error("内容链接不安全");return u.href;}
function setImage(node,value){if(!node||node.tagName!=="IMG")throw new Error("图片节点不正确");node.src=checkedURL(value,true);node.referrerPolicy="no-referrer";}
function setLink(node,value){if(!node||node.tagName!=="A")throw new Error("链接节点不正确");node.href=checkedURL(value,false);node.rel="noopener noreferrer";}`

func PreviewRuntime(channel string, moduleIDs []string) string {
	ids, _ := json.Marshal(moduleIDs)
	ch, _ := json.Marshal(channel)
	return fmt.Sprintf(`(function(){"use strict";var modules=%s,channel=%s,pending={},seq=0;
function get(id,page){page=page||1;if(modules.indexOf(id)<0||!Number.isInteger(page)||page<1||page>10000)return Promise.reject(new Error("模块或分页参数不正确"));return new Promise(function(resolve,reject){var key=String(++seq);var timer=setTimeout(function(){delete pending[key];reject(new Error("预览内容请求超时"));},15000);pending[key]={resolve:resolve,reject:reject,timer:timer};parent.postMessage({type:"site-module-request",channel:channel,request_id:key,module_id:id,page:page},"*");});}
window.addEventListener("message",function(event){var v=event.data;if(event.source!==parent||!v||v.type!=="site-module-response"||v.channel!==channel||!pending[v.request_id])return;var p=pending[v.request_id];delete pending[v.request_id];clearTimeout(p.timer);if(v.error)p.reject(new Error(v.error));else p.resolve(v.result);});
%s
window.__siteAPI=Object.freeze({get:get,setImage:setImage,setVideo:setVideo,playVideo:playVideo,pauseVideo:pauseVideo,setLink:setLink});})();`, string(ids), string(ch), previewURLHelpers+videoURLHelpers)
}

const previewURLHelpers = `function setImage(node,value){if(!node||node.tagName!=="IMG"||typeof value!=="string")throw new Error("图片节点或地址不正确");if(!value){node.removeAttribute("src");return;}var u=new URL(value);if((u.protocol!=="http:"&&u.protocol!=="https:")||u.username||u.password)throw new Error("图片链接不安全");node.src=u.href;node.referrerPolicy="no-referrer";}
function setLink(node,value){if(!node||node.tagName!=="A"||typeof value!=="string")throw new Error("链接节点不正确");if(value&&value.charAt(0)!=="/"){var u=new URL(value);if((u.protocol!=="http:"&&u.protocol!=="https:")||u.username||u.password)throw new Error("链接不安全");}node.href="#";node.title="预览不跳转："+value;node.addEventListener("click",function(e){e.preventDefault();});}`

const videoURLHelpers = `
function checkedVideo(node){if(!node||node.tagName!=="VIDEO")throw new Error("视频节点不正确");return node;}
function pauseVideo(node){checkedVideo(node).pause();}
function setVideo(node,value){checkedVideo(node);if(typeof value!=="string")throw new Error("视频地址不正确");var address="";if(value){var u=new URL(value);if((u.protocol!=="http:"&&u.protocol!=="https:")||u.username||u.password)throw new Error("视频链接不安全");address=u.href;}node.pause();node.autoplay=false;node.controls=true;node.playsInline=true;node.muted=true;node.defaultMuted=true;node.preload="metadata";if(address)node.src=address;else node.removeAttribute("src");node.load();}
function playVideo(node){checkedVideo(node);if(document.hidden||node.hidden)return Promise.resolve(false);try{var result=node.play();return Promise.resolve(result).then(function(){return true;},function(){return false;});}catch(e){return Promise.resolve(false);}}
function pausePageVideos(){document.querySelectorAll("video").forEach(function(node){node.pause();});}
document.addEventListener("visibilitychange",function(){if(document.hidden)pausePageVideos();});
window.addEventListener("pagehide",pausePageVideos);
`

func WrappedScript(source string) string {
	if strings.TrimSpace(source) == "" {
		return ""
	}
	source = strings.ReplaceAll(strings.ReplaceAll(source, "\r\n", "\n"), "\r", "\n")
	return "(function(api){\"use strict\";\n" + source + "\n})(window.__siteAPI);"
}

func AssembleScripts(document, runtime, javascript string) (string, error) {
	if strings.Contains(strings.ToLower(runtime), "</script") || strings.Contains(strings.ToLower(javascript), "</script") {
		return "", fmt.Errorf("脚本包含非法闭合标签")
	}
	root, err := html.Parse(strings.NewReader(document))
	if err != nil {
		return "", err
	}
	var body *html.Node
	var visit func(*html.Node) error
	visit = func(n *html.Node) error {
		if n.Type == html.ElementNode {
			if n.Data == "script" {
				return fmt.Errorf("原始HTML不能携带脚本")
			}
			if n.Data == "body" {
				body = n
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if err := visit(c); err != nil {
				return err
			}
		}
		return nil
	}
	if err := visit(root); err != nil {
		return "", err
	}
	if body == nil {
		return "", fmt.Errorf("页面缺少body")
	}
	for _, source := range []string{runtime, WrappedScript(javascript)} {
		if source == "" {
			continue
		}
		n := &html.Node{Type: html.ElementNode, Data: "script"}
		n.AppendChild(&html.Node{Type: html.TextNode, Data: source})
		body.AppendChild(n)
	}
	var out bytes.Buffer
	if err := html.Render(&out, root); err != nil {
		return "", err
	}
	return out.String(), nil
}

func AssemblePreview(document, channel, javascript, mediaSource string, moduleIDs []string) (string, error) {
	runtime := ""
	if javascript != "" {
		runtime = PreviewRuntime(channel, moduleIDs)
	}
	if runtime != "" {
		var err error
		document, err = AssembleScripts(document, runtime, javascript)
		if err != nil {
			return "", err
		}
	}
	root, err := html.Parse(strings.NewReader(document))
	if err != nil {
		return "", err
	}
	var head *html.Node
	var clean func(*html.Node)
	clean = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "head" {
			head = n
		}
		if n.Type == html.ElementNode && n.Data == "a" {
			attrs := n.Attr[:0]
			for _, attr := range n.Attr {
				if attr.Key != "href" && attr.Key != "target" {
					attrs = append(attrs, attr)
				}
			}
			n.Attr = attrs
		}
		for child := n.FirstChild; child != nil; {
			next := child.NextSibling
			remove := child.Type == html.ElementNode && child.Data == "base"
			if child.Type == html.ElementNode && child.Data == "meta" {
				for _, a := range child.Attr {
					if a.Key == "http-equiv" {
						remove = true
					}
				}
			}
			if remove {
				n.RemoveChild(child)
			} else {
				clean(child)
			}
			child = next
		}
	}
	clean(root)
	if head == nil {
		return "", fmt.Errorf("预览文档缺少head")
	}
	meta := &html.Node{Type: html.ElementNode, Data: "meta", Attr: []html.Attribute{{Key: "http-equiv", Val: "Content-Security-Policy"}, {Key: "content", Val: ScriptCSP(runtime, javascript, "'none'", mediaSource)}}}
	head.InsertBefore(meta, head.FirstChild)
	var out bytes.Buffer
	if err := html.Render(&out, root); err != nil {
		return "", err
	}
	return out.String(), nil
}

func ScriptCSP(runtime, javascript, connectSource, mediaSource string) string {
	if connectSource == "" {
		connectSource = "'none'"
	}
	if mediaSource == "" {
		mediaSource = "'self'"
	}
	for _, source := range []string{connectSource, mediaSource} {
		if strings.ContainsAny(source, ";\r\n") {
			return "default-src 'none'; script-src 'none'"
		}
	}
	scripts := "'none'"
	if runtime != "" {
		scripts = "'" + ScriptHash(runtime) + "'"
	}
	if javascript != "" {
		if scripts == "'none'" {
			scripts = ""
		}
		scripts += " '" + ScriptHash(WrappedScript(javascript)) + "'"
	}
	return "default-src 'none'; script-src " + scripts + "; style-src 'unsafe-inline'; img-src " + mediaSource + "; media-src " + mediaSource + "; font-src 'none'; connect-src " + connectSource + "; object-src 'none'; base-uri 'none'; frame-src 'none'; frame-ancestors 'none'; form-action 'none'; worker-src 'none'"
}
