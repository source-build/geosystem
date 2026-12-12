export function joinUrl(domain: string, path: string) {
  const cleanDomain = domain.endsWith("/") ? domain.slice(0, -1) : domain;
  const p = path.startsWith("/") ? path.slice(1) : path;
  return `${cleanDomain}/${p}`;
}
