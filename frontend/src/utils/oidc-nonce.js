export function newLoginNonce(random = crypto.getRandomValues.bind(crypto)) {
  const bytes = random(new Uint8Array(16));
  return btoa(String.fromCharCode(...bytes)).replace(/\+/g, "-").replace(/\//g, "_").replace(/=+$/, "");
}

export function googleLoginRequest(credential, nonce) {
  return { id_token: credential, nonce };
}
