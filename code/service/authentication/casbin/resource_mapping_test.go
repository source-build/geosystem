package casbin

import (
	"encoding/json"
	"fmt"
	"testing"
)

const testJSON = `[
  {"name": "QueryDeptList", "path": "/user/tenant/dept/list", "method": "GET"},
  {"name": "CreateDept", "path": "/user/tenant/dept", "method": "POST"},
  {"name": "UpdateDept", "path": "/user/tenant/dept/:id", "method": "PUT"},
  {"name": "DeleteDept", "path": "/user/tenant/dept/:id", "method": "DELETE"},
  {"name": "QueryDeptMemberList", "path": "/user/tenant/dept-member/list", "method": "GET"},
  {"name": "AddDeptMember", "path": "/user/tenant/dept-member", "method": "POST"},
  {"name": "RemoveDeptMember", "path": "/user/tenant/dept-member/:id", "method": "DELETE"},
  {"name": "QueryTenantUserList", "path": "/user/tenant/user/list", "method": "GET"},
  {"name": "CreateTenantUser", "path": "/user/tenant/user", "method": "POST"},
  {"name": "UpdateTenantUser", "path": "/user/tenant/user/:id", "method": "PUT"},
  {"name": "DeleteTenantUser", "path": "/user/tenant/user/:id", "method": "DELETE"},
  {"name": "QueryUserInfo", "path": "/user/info", "method": "GET"},
  {"name": "UpdateUserInfo", "path": "/user/info", "method": "PUT"},
  {"name": "TenantLogin", "path": "/user/login/tenant", "method": "POST"},
  {"name": "AdminLogin", "path": "/user/login/admin", "method": "POST"},
  {"name": "CreateSystemRole", "path": "/system/system-role", "method": "POST"},
  {"name": "UpdateSystemRole", "path": "/system/system-role/:id", "method": "PUT"},
  {"name": "DeleteSystemRole", "path": "/system/system-role/:id", "method": "DELETE"},
  {"name": "SystemRoleList", "path": "/system/system-role/list", "method": "GET"},
  {"name": "SystemRoleTree", "path": "/system/system-role/tree", "method": "GET"},
  {"name": "ResourceMappingList", "path": "/system/resource-mapping/list", "method": "GET"},
  {"name": "CreateResourceMapping", "path": "/system/resource-mapping", "method": "POST"},
  {"name": "UpdateResourceMapping", "path": "/system/resource-mapping/:id", "method": "PUT"},
  {"name": "DeleteResourceMapping", "path": "/system/resource-mapping/:id", "method": "DELETE"},
  {"name": "UploadFile", "path": "/common/upload", "method": "POST"},
  {"name": "GetCityList", "path": "/common/city/list", "method": "(GET)"},
  {"name": "MultiMethodResource", "path": "/test/multi-method", "method": "(GET)|(POST)|(PUT)"}
]`

type testCase struct {
	path   string
	method string
	want   string
}

func TestMatchResourceName(t *testing.T) {
	if err := updateLocalStore([]byte(testJSON)); err != nil {
		t.Fatalf("updateLocalStore failed: %v", err)
	}

	fmt.Printf("精确路径(exactMap): %d 条\n", len(globalResourceStore.exactMap))
	fmt.Printf("模式路径(patterns): %d 条\n", len(globalResourceStore.patterns))
	fmt.Println()

	var count int
	for _, entries := range globalResourceStore.exactMap {
		count += len(entries)
	}
	fmt.Printf("exactMap entries: %d, patterns entries: %d\n\n", count, len(globalResourceStore.patterns))

	cases := []testCase{
		{"/user/tenant/dept/list", "GET", "QueryDeptList"},
		{"/user/tenant/dept", "POST", "CreateDept"},
		{"/user/info", "GET", "QueryUserInfo"},
		{"/user/info", "PUT", "UpdateUserInfo"},
		{"/system/system-role/list", "GET", "SystemRoleList"},
		{"/system/system-role/tree", "GET", "SystemRoleTree"},
		{"/common/upload", "POST", "UploadFile"},

		{"/user/tenant/dept/123", "PUT", "UpdateDept"},
		{"/user/tenant/dept/456", "DELETE", "DeleteDept"},
		{"/user/tenant/dept-member/789", "DELETE", "RemoveDeptMember"},
		{"/user/tenant/user/100", "PUT", "UpdateTenantUser"},
		{"/user/tenant/user/200", "DELETE", "DeleteTenantUser"},
		{"/system/system-role/5", "PUT", "UpdateSystemRole"},
		{"/system/system-role/5", "DELETE", "DeleteSystemRole"},
		{"/system/resource-mapping/10", "PUT", "UpdateResourceMapping"},
		{"/system/resource-mapping/10", "DELETE", "DeleteResourceMapping"},

		{"/user/tenant/dept/list", "DELETE", "DeleteDept"},

		{"/common/city/list", "GET", "GetCityList"},

		{"/test/multi-method", "GET", "MultiMethodResource"},
		{"/test/multi-method", "POST", "MultiMethodResource"},
		{"/test/multi-method", "PUT", "MultiMethodResource"},

		{"/not/exist", "GET", ""},
		{"/user/tenant/dept", "GET", ""},
	}

	for _, c := range cases {
		got := MatchResourceName(c.path, c.method)
		status := "PASS"
		if got != c.want {
			status = "FAIL"
		}
		fmt.Printf("[%s]  path=%-40s method=%-8s want=%-25s got=%s\n", status, c.path, c.method, c.want, got)
		if got != c.want {
			t.Errorf("MatchResourceName(%q, %q) = %q, want %q", c.path, c.method, got, c.want)
		}
	}
}

func TestPrintJSON(t *testing.T) {
	var list []struct {
		Name   string `json:"name"`
		Path   string `json:"path"`
		Method string `json:"method"`
	}
	if err := json.Unmarshal([]byte(testJSON), &list); err != nil {
		t.Fatal(err)
	}
	fmt.Printf("共 %d 条资源映射\n", len(list))
}
