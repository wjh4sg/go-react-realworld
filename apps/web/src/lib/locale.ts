import { readLocale } from './storage'

export function resolveInitialLocale(
  savedLocale: string | null,
  browserLanguage: string,
  configuredDefaultLocale: string | undefined,
) {
  if (savedLocale) {
    return savedLocale
  }

  const browserLocale = browserLanguage.toLowerCase().startsWith('zh') ? 'zh' : 'en'
  if (browserLocale === 'zh') {
    return 'zh'
  }

  return configuredDefaultLocale ?? 'en'
}

export function getInitialLocale() {
  return resolveInitialLocale(readLocale(), navigator.language, import.meta.env.VITE_DEFAULT_LOCALE)
}
