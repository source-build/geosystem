export function isDynamicPattern(pattern: string): boolean {
  return pattern.includes(":");
}

function patternToRegex(pattern: string): RegExp {
  const escaped = pattern
    .replace(/[.+?^${}()|[\]\\]/g, "\\$&")
    .replace(/\\:/g, ":")
    .replace(/:[a-zA-Z_][\w]*\+?/g, "[^/]+")
    .replace(/\(([^)]*)\)/g, "(?:$1)?");

  return new RegExp(`^${escaped}$`);
}

export function matchPath(pattern: string, path: string): boolean {
  const regex = patternToRegex(pattern);
  return regex.test(path);
}
