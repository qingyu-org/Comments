import { describe, expect, it } from 'vitest'
import { resolveServerPathFrom } from './server-path'

const base = 'https://comments.example/sidebar/?pageKey=%2Fpost%2F1'

describe('resolveServerPathFrom', () => {
  it('resolves an API path relative to the sidebar root without duplicating /api/v2', () => {
    expect(resolveServerPathFrom('/api/v2/auth/generic', '..', base)).toBe(
      'https://comments.example/api/v2/auth/generic',
    )
  })

  it('keeps the provider query string from identity binds', () => {
    expect(resolveServerPathFrom('/api/v2/auth/generic?state=atkbind.abc', '..', base)).toBe(
      'https://comments.example/api/v2/auth/generic?state=atkbind.abc',
    )
  })

  it('prefixes paths that are relative to /api/v2', () => {
    expect(resolveServerPathFrom('/auth/generic', '..', base)).toBe(
      'https://comments.example/api/v2/auth/generic',
    )
    expect(resolveServerPathFrom('auth/github', '..', base)).toBe(
      'https://comments.example/api/v2/auth/github',
    )
  })

  it('uses an absolute server address when configured', () => {
    expect(
      resolveServerPathFrom('/api/v2/auth/generic', 'https://comments.example/', base),
    ).toBe('https://comments.example/api/v2/auth/generic')
  })
})
