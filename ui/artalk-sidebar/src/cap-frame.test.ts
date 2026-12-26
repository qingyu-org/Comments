import { existsSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { resolve } from 'node:path'
import { describe, expect, it } from 'vitest'

// jsdom 29 does not ship TypeScript declarations, so only describe the small
// surface this test uses.
interface TestWindow extends Window {
  CustomEvent: typeof CustomEvent
  CAP_CUSTOM_WASM_URL?: string
  CAP_CUSTOM_HASHWX_URL?: string
  __loaded?: Array<{ src: string; wasm?: string; hash?: string }>
  __resets?: number
  fetch: (input: string, init?: RequestInit) => Promise<Response>
}

interface DomHandle {
  window: TestWindow
}

type RequestHandler = (
  request: { url: string },
  context: { element: Element | null },
) => Response | undefined

const { JSDOM, requestInterceptor } = createRequire(import.meta.url)('jsdom') as {
  JSDOM: new (
    html: string,
    options: {
      url: string
      runScripts: 'dangerously'
      resources: { interceptors: unknown[] }
      beforeParse: (window: TestWindow) => void
    },
  ) => DomHandle
  requestInterceptor: (handler: RequestHandler) => unknown
}

const templatePath = [
  resolve(process.cwd(), '../../internal/captcha/pages/capjs.html'),
  resolve(process.cwd(), 'internal/captcha/pages/capjs.html'),
].find((path) => existsSync(path))
if (!templatePath) throw new Error('cannot locate internal/captcha/pages/capjs.html')

const template = readFileSync(templatePath, 'utf8')

function renderFrame(): string {
  return template
    .replaceAll('{{.api_endpoint}}', 'https://cap.example')
    .replaceAll('{{.key_id}}', 'site-id')
}

const localWidget = `
  window.__loaded = (window.__loaded || []).concat([{
    src: 'local',
    wasm: window.CAP_CUSTOM_WASM_URL,
    hash: window.CAP_CUSTOM_HASHWX_URL,
  }]);
  document.querySelector('cap-widget').reset = () => {
    window.__resets = (window.__resets || 0) + 1;
  };
`

const cdnWidget = `
  window.__loaded = (window.__loaded || []).concat([{
    src: 'cdn',
    wasm: window.CAP_CUSTOM_WASM_URL,
    hash: window.CAP_CUSTOM_HASHWX_URL,
  }]);
  document.querySelector('cap-widget').reset = () => {
    window.__resets = (window.__resets || 0) + 1;
  };
`

function respondScript(body: string): Response {
  return new Response(body, {
    status: 200,
    headers: { 'Content-Type': 'application/javascript' },
  })
}

function mountFrame(
  resource: (url: string) => Response | undefined,
  verifyResponse?: () => Response,
) {
  const requests: string[] = []
  const fetches: Array<{ url: string; init?: RequestInit }> = []

  const dom = new JSDOM(renderFrame(), {
    url: 'https://atk.example/api/v2/captcha/',
    runScripts: 'dangerously',
    resources: {
      interceptors: [
        requestInterceptor((request) => {
          requests.push(request.url)
          return resource(request.url)
        }),
      ],
    },
    beforeParse(window) {
      window.fetch = async (input, init) => {
        fetches.push({ url: input, init })
        return verifyResponse ? verifyResponse() : new Response('{}')
      }
    },
  })

  return { dom, requests, fetches }
}

async function waitFor<T>(read: () => T | undefined, timeout = 2000): Promise<T> {
  const started = Date.now()
  while (Date.now() - started < timeout) {
    const value = read()
    if (value !== undefined) return value
    await new Promise((resolve) => setTimeout(resolve, 10))
  }
  throw new Error('timed out waiting for condition')
}

describe('Cap captcha iframe', () => {
  it('loads the Cap server widget and local WASM assets', async () => {
    const { dom, requests } = mountFrame((url) =>
      url === 'https://cap.example/assets/widget.js' ? respondScript(localWidget) : undefined,
    )
    try {
      const loaded = await waitFor(() => dom.window.__loaded)
      expect(requests).toEqual(['https://cap.example/assets/widget.js'])
      expect(loaded).toEqual([
        {
          src: 'local',
          wasm: 'https://cap.example/assets/cap_wasm_bg.wasm',
          hash: 'https://cap.example/assets/hashwx.wasm',
        },
      ])
    } finally {
      dom.window.close()
    }
  })

  it('falls back to the pinned CDN widget without local WASM overrides', async () => {
    const { dom, requests } = mountFrame((url) => {
      if (url === 'https://cap.example/assets/widget.js') return new Response('', { status: 404 })
      if (url === 'https://cdn.jsdelivr.net/npm/cap-widget@0.1.69') return respondScript(cdnWidget)
      return undefined
    })
    try {
      const loaded = await waitFor(() => dom.window.__loaded)
      expect(requests).toEqual([
        'https://cap.example/assets/widget.js',
        'https://cdn.jsdelivr.net/npm/cap-widget@0.1.69',
      ])
      expect(loaded).toEqual([{ src: 'cdn' }])
      expect(dom.window.CAP_CUSTOM_WASM_URL).toBeUndefined()
      expect(dom.window.CAP_CUSTOM_HASHWX_URL).toBeUndefined()
    } finally {
      dom.window.close()
    }
  })

  it('shows an error when both the local and CDN widgets fail', async () => {
    const { dom } = mountFrame((url) => {
      if (url === 'https://cap.example/assets/widget.js') return new Response('', { status: 404 })
      if (url === 'https://cdn.jsdelivr.net/npm/cap-widget@0.1.69') {
        return new Response('', { status: 503 })
      }
      return undefined
    })
    try {
      const error = await waitFor(() => {
        const text = dom.window.document.getElementById('error')?.textContent
        return text ? text : undefined
      })
      expect(error).toBe('The CAPTCHA could not load. Please try again.')
    } finally {
      dom.window.close()
    }
  })

  it('posts the solved token to /captcha/verify and resets on rejection', async () => {
    const { dom, fetches } = mountFrame(
      (url) =>
        url === 'https://cap.example/assets/widget.js' ? respondScript(localWidget) : undefined,
      () => new Response(JSON.stringify({ msg: 'Verification failed' }), { status: 403 }),
    )
    try {
      await waitFor(() => dom.window.__loaded)
      const widget = dom.window.document.querySelector('cap-widget')
      widget?.dispatchEvent(
        new dom.window.CustomEvent('solve', { detail: { token: 'solved-token' } }),
      )

      const call = await waitFor(() => fetches[0])
      expect(call.url).toBe('/api/v2/captcha/verify')
      expect(call.init?.method).toBe('POST')
      expect(call.init?.headers).toEqual({ 'Content-Type': 'application/json' })
      expect(call.init?.body).toBe(JSON.stringify({ value: 'solved-token' }))

      const error = await waitFor(
        () => dom.window.document.getElementById('error')?.textContent || undefined,
      )
      expect(error).toBe('Verification failed. Please try again.')
      expect(dom.window.__resets).toBe(1)
    } finally {
      dom.window.close()
    }
  })

  it('keeps the widget solved when verification succeeds', async () => {
    const { dom, fetches } = mountFrame(
      (url) =>
        url === 'https://cap.example/assets/widget.js' ? respondScript(localWidget) : undefined,
      () => new Response(JSON.stringify({ msg: 'ok' }), { status: 200 }),
    )
    try {
      await waitFor(() => dom.window.__loaded)
      const widget = dom.window.document.querySelector('cap-widget')
      widget?.dispatchEvent(new dom.window.CustomEvent('solve', { detail: { token: 'token-ok' } }))

      await waitFor(() => fetches[0])
      await new Promise((resolve) => setTimeout(resolve, 20))
      expect(dom.window.document.getElementById('error')?.textContent).toBe('')
      expect(dom.window.__resets).toBeUndefined()
    } finally {
      dom.window.close()
    }
  })
})
