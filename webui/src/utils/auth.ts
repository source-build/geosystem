import { Base64 } from "js-base64";

const TOKEN_NAME = import.meta.env.VITE_APP_TOKEN_NAME;
const USER_INFO = import.meta.env.VITE_APP_USER_INFO;

export function hasUserInfo(): boolean {
  const res = localStorage.getItem(USER_INFO);
  return res != null;
}

export function getLocalStoreUserInfo() {
  const res = localStorage.getItem(USER_INFO);
  if (!res) return null;

  return JSON.parse(Base64.decode(res));
}

export function setUserInfoToLocalStore(uInfo: any) {
  localStorage.setItem(USER_INFO, Base64.encode(JSON.stringify(uInfo)));
}

export function setTokenToLocalStore(token: string) {
  document.cookie = `tk=${token}; path=/; max-age=66000`;
  localStorage.setItem(TOKEN_NAME, token);
}

export function getLocalStoreToken(): string {
  return localStorage.getItem(TOKEN_NAME) as string;
}

export function delTokenUser() {
  localStorage.removeItem(TOKEN_NAME);
  localStorage.removeItem(USER_INFO);
}

export function getAccountBalanceType(): "tenant" | "user" {
  const userInfo = getLocalStoreUserInfo();
  const platformId = String(userInfo?.platform_id || "");
  if (platformId.startsWith("1")) return "tenant";
  if (platformId.startsWith("3")) return "user";

  const roles = String(userInfo?.roles || "")
    .split(",")
    .map((role) => role.trim());
  return roles.includes("tenant") || roles.includes("superTenant")
    ? "tenant"
    : "user";
}

export function getRole(): string | null {
  const userInfo = getLocalStoreUserInfo();
  if (!userInfo) return null;
  if (!userInfo.roles) return null;
  return userInfo.roles.split(",")[0];
}

export function isSuperAdmin(): boolean {
  const role = getRole();
  return role === "root";
}
