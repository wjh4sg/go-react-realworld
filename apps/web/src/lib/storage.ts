const tokenKey = 'conduit.token'
const localeKey = 'conduit.locale'

export function readToken() {
  return window.localStorage.getItem(tokenKey)
}

export function writeToken(token: string) {
  window.localStorage.setItem(tokenKey, token)
}

export function clearToken() {
  window.localStorage.removeItem(tokenKey)
}

export function readLocale() {
  return window.localStorage.getItem(localeKey)
}

export function writeLocale(locale: string) {
  window.localStorage.setItem(localeKey, locale)
}
