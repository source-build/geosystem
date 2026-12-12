package siteanalytics

import (
	"strconv"
	"strings"

	"sourcebuild.cn/code/microservices/internal/sitecontent"
)

const VisitPath = "/_site/analytics/visit"

func InjectForHost(body []byte, csp string, projectID uint, host string) ([]byte, string) {
	document := string(body)
	end := strings.LastIndex(strings.ToLower(document), "</body>")
	if end < 0 || csp == "" {
		return body, csp
	}
	script := strings.ReplaceAll(visitScript, "PROJECT_ID", strconv.FormatUint(uint64(projectID), 10))
	hash := "'" + sitecontent.ScriptHash(script) + "'"
	parts := strings.Split(csp, ";")
	scriptFound, connectFound := false, false
	for i, part := range parts {
		fields := strings.Fields(part)
		if len(fields) == 0 {
			continue
		}
		if fields[0] != "script-src" && fields[0] != "connect-src" {
			continue
		}
		values := []string{fields[0]}
		for _, value := range fields[1:] {
			if value != "'none'" {
				values = append(values, value)
			}
		}
		if fields[0] == "script-src" {
			values = append(values, hash)
			scriptFound = true
		} else {
			values = append(values, "https://"+host+VisitPath)
			connectFound = true
		}
		parts[i] = strings.Join(values, " ")
	}
	if !scriptFound {
		parts = append(parts, "script-src "+hash)
	}
	if !connectFound {
		parts = append(parts, "connect-src https://"+host+VisitPath)
	}
	return []byte(document[:end] + "<script>" + script + "</script>" + document[end:]), strings.Join(parts, "; ")
}

const visitScript = `(function(){"use strict";
if(navigator.doNotTrack==="1"||window.doNotTrack==="1"||navigator.globalPrivacyControl===true)return;
function randomID(){var a=new Uint8Array(16);crypto.getRandomValues(a);return Array.from(a,function(v){return v.toString(16).padStart(2,"0");}).join("");}
function send(){try{
var event=randomID(),visitor="",key="sb-visit-PROJECT_ID",now=Date.now();
try{var saved=JSON.parse(localStorage.getItem(key)||"null");if(saved&&/^[a-f0-9]{32}$/.test(saved.id)&&saved.expires>now){visitor=saved.id;}else{visitor=randomID();localStorage.setItem(key,JSON.stringify({id:visitor,expires:now+90*86400000}));}}catch(e){visitor="";}
var q=new URLSearchParams(location.search),data={event_id:event,visitor_id:visitor,path:location.pathname,referrer:document.referrer.slice(0,2048),source:(q.get("utm_source")||"").slice(0,128),medium:(q.get("utm_medium")||"").slice(0,128),campaign:(q.get("utm_campaign")||"").slice(0,128)};
function attempt(retry){var controller=new AbortController(),timer=setTimeout(function(){controller.abort();},3000);fetch("/_site/analytics/visit",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(data),credentials:"omit",cache:"no-store",redirect:"error",keepalive:true,signal:controller.signal}).then(function(r){clearTimeout(timer);if(retry&&r.status>=500)setTimeout(function(){attempt(false);},1000);}).catch(function(){clearTimeout(timer);if(retry)setTimeout(function(){attempt(false);},1000);});}attempt(true);
}catch(e){}}
if(document.visibilityState==="prerender"||document.visibilityState==="hidden"){function visible(){if(document.visibilityState==="visible"){document.removeEventListener("visibilitychange",visible);send();}}document.addEventListener("visibilitychange",visible);}else{send();}
})();`
