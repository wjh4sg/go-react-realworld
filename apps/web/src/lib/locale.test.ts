import { describe, expect, it } from 'vitest'
import { resolveInitialLocale } from './locale'

describe('resolveInitialLocale', () => {
  it('prefers a saved locale over browser and env defaults', () => {
    expect(resolveInitialLocale('zh', 'en-US', 'en')).toBe('zh')
  })

  it('prefers Chinese when the browser language is Chinese even if the env default is English', () => {
    expect(resolveInitialLocale(null, 'zh-CN', 'en')).toBe('zh')
  })

  it('falls back to the configured default locale for non-Chinese browsers', () => {
    expect(resolveInitialLocale(null, 'en-US', 'en')).toBe('en')
  })
})
