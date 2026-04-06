import type { ApiErrorPayload } from '../types'

function normalizeMessage(message: string) {
  return message.toLowerCase().replace(/\s+/g, '_').replace(/[^a-z_]/g, '')
}

export function mapErrors(payload: ApiErrorPayload | undefined, t: (key: string, options?: Record<string, unknown>) => string) {
  if (!payload?.errors) {
    return [t('error_fallback')]
  }

  return Object.entries(payload.errors).flatMap(([field, messages]) =>
    messages.map((message) => {
      const normalized = normalizeMessage(message)
      const mapped = t(`validation_${normalized}`, { defaultValue: message })
      if (field === 'body') {
        return t(`error_${normalized}`, { defaultValue: mapped })
      }
      return `${field} ${mapped}`
    }),
  )
}
