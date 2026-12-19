export function normalizeServerRoot(server?: string) {
  return (server || '.').replace(/\/+$/, '') || '.'
}

/**
 * Resolve an API-provided path (for example `/auth/github` or
 * `/api/v2/auth/github`) against the Artalk server that the console uses.
 * Provider descriptions already carry the `/api/v2` prefix, so avoid adding
 * it twice.
 */
export function resolveServerPathFrom(path: string, server: string | undefined, baseHref: string) {
  const root = normalizeServerRoot(server)
  const normalized = path.replace(/^\/+/, '')
  const apiPath = normalized.startsWith('api/v2/') ? normalized : `api/v2/${normalized}`
  return new URL(`${root}/${apiPath}`, baseHref).toString()
}
