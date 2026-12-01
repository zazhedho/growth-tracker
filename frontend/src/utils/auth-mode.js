export function parseAuthMode(searchParams) {
  const mode = searchParams.get("mode");
  return mode === "daftar" || mode === "lupa" ? mode : "login";
}

export function authModeHref(pathname, searchParams, mode) {
  const params = new URLSearchParams(searchParams);
  if (mode === "login") {
    params.delete("mode");
  } else {
    params.set("mode", mode);
  }
  const query = params.toString();
  return query ? pathname + "?" + query : pathname;
}
