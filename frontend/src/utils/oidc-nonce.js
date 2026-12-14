export function newLoginNonce(random = crypto.getRandomValues.bind(crypto)) {
  const bytes = random(new Uint8Array(16));
  return btoa(String.fromCodePoint(...bytes)).replaceAll("+", "-").replaceAll("/", "_").replaceAll("=", "");
}

export function googleLoginRequest(credential, nonce) {
  return { id_token: credential, nonce };
}
