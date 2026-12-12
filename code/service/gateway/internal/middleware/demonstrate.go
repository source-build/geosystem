package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"strings"
)

type routeRule struct {
	Method string
	Path   string
}

var rules = []routeRule{
	{Method: "POST", Path: "/system/system-menu/menu"},
	{Method: "PUT", Path: "/system/system-menu/menu/:id"},
	{Method: "POST", Path: "/system/system-role/role"},
	{Method: "PUT", Path: "/system/system-role/role/:id"},
	{Method: "DELETE", Path: "/system/system-role/role/:id"},
	{Method: "POST", Path: "/system/system-menu-role/add"},
	{Method: "DELETE", Path: "/system/system-menu-role/del"},
	{Method: "POST", Path: "/system/dict/add"},
	{Method: "PUT", Path: "/system/dict/put/:id"},
	{Method: "DELETE", Path: "/system/dict/del/:id"},
	{Method: "PUT", Path: "/system/application-agreement"},
	{Method: "POST", Path: "/system/wechat-web/menus"},
	{Method: "PUT", Path: "/system/wechat-web/release-menus"},
	{Method: "PUT", Path: "/system/settings/business-config"},
	{Method: "PUT", Path: "/system/system-config/care-order"},
	{Method: "PUT", Path: "/system/settings/config"},
	{Method: "POST", Path: "/system/customer-service/save"},
	{Method: "GET", Path: "/system/customer-service/info"},

	{Method: "POST", Path: "/authentication/api-policy/add"},
	{Method: "DELETE", Path: "/authentication/api-policy/del"},
	{Method: "POST", Path: "/authentication/api-resource/add"},
	{Method: "PUT", Path: "/authentication/api-resource/edit/:id"},
	{Method: "DELETE", Path: "/authentication/api-resource/del/:id"},

	{Method: "POST", Path: "/push/mp/template"},
	{Method: "PUT", Path: "/push/mp/template/:id"},
	{Method: "DELETE", Path: "/push/mp/template/:id"},
	{Method: "POST", Path: "/push/sms/template"},
	{Method: "PUT", Path: "/push/sms/template/:id"},
	{Method: "DELETE", Path: "/push/sms/template/:id"},

	{Method: "POST", Path: "/care/adm/sys-service-package"},
	{Method: "PUT", Path: "/care/adm/sys-service-package/:id"},
	{Method: "DELETE", Path: "/care/adm/sys-service-package/:id"},
	{Method: "POST", Path: "/care/adm/sys-service-package-item"},
	{Method: "PUT", Path: "/care/adm/sys-service-package-item/:id"},
	{Method: "DELETE", Path: "/care/adm/sys-service-package-item/:id"},
}

func Demonstrate() gin.HandlerFunc {
	return func(c *gin.Context) {
		pathStr := c.Request.URL.Path
		if matchRoute(rules, c.Request.Method, pathStr) {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"code": 10403, "msg": "当前处于演示环境，部分接口已被保护，无法修改数据"})
			return
		}

		c.Request.Header.Add("X-Demonstrate", "true")

		c.Next()
		return
	}
}

func matchRoute(rules []routeRule, method string, path string) bool {
	path = cleanPath(path)
	for _, rule := range rules {
		if strings.ToUpper(rule.Method) != strings.ToUpper(method) {
			continue
		}
		if match(cleanPath(rule.Path), path) {
			return true
		}
	}
	return false
}

func cleanPath(path string) string {
	path = strings.Trim(path, "/")
	if path == "" {
		return "/"
	}
	return "/" + path
}

func match(pattern, target string) bool {
	patternParts := strings.Split(pattern, "/")
	targetParts := strings.Split(target, "/")

	if len(patternParts) != len(targetParts) {
		if strings.Contains(pattern, "/*") {
			base := strings.Split(pattern, "/*")[0]
			return strings.HasPrefix(target, base)
		}
		return false
	}

	for i := 0; i < len(patternParts); i++ {
		p := patternParts[i]
		t := targetParts[i]

		if p == "*" {
			continue
		}
		if strings.HasPrefix(p, ":") {
			continue
		}
		if p != t {
			return false
		}
	}
	return true
}
