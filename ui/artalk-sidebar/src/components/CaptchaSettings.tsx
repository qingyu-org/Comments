import { Button, Input, Modal, Spinner, toast } from '@heroui/react'
import { Play } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { Row, Section, ToggleRow } from '@/components/security/Section'
import { SelectField } from '@/components/ui/SelectField'
import { resolveServerPath } from '@/lib/account-api'
import { errorMessage } from '@/lib/api'
import { hoverTitle } from '@/lib/hover-title'
import { t } from '@/lib/i18n'
import {
  CAPTCHA_TYPES,
  securityApi,
  type CapJSKeys,
  type CaptchaConfig,
  type ProviderKeys,
} from '@/lib/security'

/**
 * Captcha provider and challenge settings.
 *
 * This is site configuration, not rate limiting: it decides which challenge the
 * comment form and sign-in endpoints show. The 安全防护 page only chooses
 * whether an over-limit client is asked to solve it.
 */
export function CaptchaSettings({
  captcha,
  onChange,
}: {
  captcha: CaptchaConfig
  onChange: (values: Partial<CaptchaConfig>) => void
}) {
  return (
    <Section title={t('captcha')} description={t('securityCaptchaDesc')}>
      <ToggleRow
        label={t('securityCaptchaEnable')}
        isSelected={captcha.enabled}
        onChange={(enabled) => onChange({ enabled })}
      />
      <ToggleRow
        label={t('securityCaptchaAlways')}
        isSelected={captcha.always}
        onChange={(always) => onChange({ always })}
      />
      <Row label={t('securityCaptchaType')}>
        <SelectField
          value={captcha.captcha_type}
          onChange={(captcha_type) => onChange({ captcha_type })}
          options={CAPTCHA_TYPES.map((type) => ({ value: type, label: type }))}
        />
      </Row>
      <div className="grid grid-cols-2 gap-1.5">
        <Row label={t('securityCaptchaLimit')}>
          <Input
            type="number"
            min={0}
            value={String(captcha.action_limit)}
            onChange={(event) => onChange({ action_limit: Number(event.target.value) || 0 })}
          />
        </Row>
        <Row label={t('securityCaptchaReset')}>
          <Input
            type="number"
            min={0}
            value={String(captcha.action_reset)}
            onChange={(event) => onChange({ action_reset: Number(event.target.value) || 0 })}
          />
        </Row>
      </div>
      <CaptchaCredentials captcha={captcha} onChange={onChange} />
    </Section>
  )
}

/** 验证码服务商的密钥，随上方选择的服务商切换。 */
function CaptchaCredentials({
  captcha,
  onChange,
}: {
  captcha: CaptchaConfig
  onChange: (values: Partial<CaptchaConfig>) => void
}) {
  const type = captcha.captcha_type

  if (type === 'turnstile' || type === 'recaptcha' || type === 'hcaptcha') {
    const keys = captcha[type]
    const update = (patch: Partial<ProviderKeys>) =>
      onChange({ [type]: { ...keys, ...patch } } as Partial<CaptchaConfig>)

    return (
      <div className="space-y-1.5 border-t border-border pt-2">
        <Row label={t('securityCaptchaSiteKey')}>
          <Input
            fullWidth
            autoComplete="off"
            value={keys.site_key}
            onChange={(event) => update({ site_key: event.target.value })}
          />
        </Row>
        <Row label={t('securityCaptchaSecretKey')}>
          <Input
            fullWidth
            type="password"
            autoComplete="off"
            value={keys.secret_key}
            onChange={(event) => update({ secret_key: event.target.value })}
          />
        </Row>
      </div>
    )
  }

  if (type === 'geetest') {
    return (
      <div className="space-y-1.5 border-t border-border pt-2">
        <Row label="Geetest Captcha ID">
          <Input
            fullWidth
            autoComplete="off"
            value={captcha.geetest.captcha_id}
            onChange={(event) =>
              onChange({ geetest: { ...captcha.geetest, captcha_id: event.target.value } })
            }
          />
        </Row>
        <Row label="Geetest Captcha Key">
          <Input
            fullWidth
            type="password"
            autoComplete="off"
            value={captcha.geetest.captcha_key}
            onChange={(event) =>
              onChange({ geetest: { ...captcha.geetest, captcha_key: event.target.value } })
            }
          />
        </Row>
      </div>
    )
  }

  if (type === 'capjs') {
    return <CapCredentials capjs={captcha.capjs} onChange={(capjs) => onChange({ capjs })} />
  }

  return null
}

type CapTestStatus = 'loading' | 'ready' | 'verifying' | 'success' | 'error'

interface CapTestState {
  id: string
  url: string
  status: CapTestStatus
  message: string
}

function CapCredentials({
  capjs,
  onChange,
}: {
  capjs: CapJSKeys
  onChange: (capjs: CapJSKeys) => void
}) {
  const [test, setTest] = useState<CapTestState | null>(null)
  const [starting, setStarting] = useState(false)
  const iframeRef = useRef<HTMLIFrameElement>(null)

  const patch = (next: Partial<CapJSKeys>) => onChange({ ...capjs, ...next })
  const endpoint = capjs.api_endpoint.trim().replace(/\/+$/, '')
  const defaultWidgetURL = endpoint
    ? `${endpoint}/assets/widget.js`
    : 'https://cap.example.com/assets/widget.js'
  const defaultWasmURL = endpoint
    ? `${endpoint}/assets/cap_wasm_bg.wasm`
    : 'https://cap.example.com/assets/cap_wasm_bg.wasm'
  const defaultHashWXURL = endpoint
    ? `${endpoint}/assets/hashwx.wasm`
    : 'https://cap.example.com/assets/hashwx.wasm'

  const closeTest = () => {
    if (starting) return
    setTest(null)
  }

  const startTest = async () => {
    if (starting) return
    if (!capjs.api_endpoint.trim() || !capjs.key_id.trim() || !capjs.secret_key.trim()) {
      toast.danger(t('securityCaptchaTestRequired'))
      return
    }
    setStarting(true)
    try {
      const session = await securityApi.createCapTest(capjs, window.location.origin)
      setTest({
        id: session.id,
        url: resolveServerPath(session.url),
        status: 'loading',
        message: '',
      })
    } catch (error) {
      toast.danger(errorMessage(error) || t('opFailed'))
    } finally {
      setStarting(false)
    }
  }

  const testId = test?.id
  const testURL = test?.url
  useEffect(() => {
    if (!testId || !testURL) return
    const iframeOrigin = new URL(testURL, window.location.href).origin
    const onMessage = (event: MessageEvent) => {
      const iframe = iframeRef.current
      if (event.origin !== iframeOrigin || !iframe || event.source !== iframe.contentWindow) return
      const data = event.data as {
        type?: string
        id?: string
        event?: string
        token?: string
        message?: string
      } | null
      if (!data || data.type !== 'artalk-captcha-test' || data.id !== testId) return

      if (data.event === 'solve' && typeof data.token === 'string') {
        setTest((prev) =>
          prev && prev.id === testId ? { ...prev, status: 'verifying', message: '' } : prev,
        )
        void securityApi
          .verifyCapTest(testId, data.token)
          .then(() => {
            setTest((prev) =>
              prev && prev.id === testId ? { ...prev, status: 'success', message: '' } : prev,
            )
            iframe.contentWindow?.postMessage(
              {
                type: 'artalk-captcha-test',
                id: testId,
                event: 'success',
                message: t('securityCaptchaTestPassed'),
              },
              iframeOrigin,
            )
          })
          .catch((error: unknown) => {
            const message = errorMessage(error) || t('securityCaptchaTestFailed')
            setTest((prev) =>
              prev && prev.id === testId ? { ...prev, status: 'error', message } : prev,
            )
            iframe.contentWindow?.postMessage(
              {
                type: 'artalk-captcha-test',
                id: testId,
                event: 'reset',
                message: t('securityCaptchaTestFailed'),
              },
              iframeOrigin,
            )
          })
      } else if (data.event === 'error') {
        setTest((prev) =>
          prev && prev.id === testId
            ? { ...prev, status: 'error', message: t('securityCaptchaTestFailed') }
            : prev,
        )
      }
    }

    window.addEventListener('message', onMessage)
    return () => window.removeEventListener('message', onMessage)
  }, [testId, testURL])

  const statusText = !test
    ? ''
    : test.status === 'loading'
      ? t('securityCaptchaTestLoading')
      : test.status === 'ready'
        ? t('securityCaptchaTestReady')
        : test.status === 'verifying'
          ? t('securityCaptchaTestVerifying')
          : test.status === 'success'
            ? t('securityCaptchaTestPassed')
            : test.message || t('securityCaptchaTestFailed')

  return (
    <div className="space-y-1.5 border-t border-border pt-2">
      <Row label={t('securityCaptchaKeyID')}>
        <Input
          fullWidth
          autoComplete="off"
          value={capjs.key_id}
          onChange={(event) => patch({ key_id: event.target.value })}
        />
      </Row>
      <Row label={t('securityCaptchaSecretKey')}>
        <Input
          fullWidth
          type="password"
          autoComplete="off"
          value={capjs.secret_key}
          onChange={(event) => patch({ secret_key: event.target.value })}
        />
      </Row>
      <Row label={t('securityCaptchaEndpoint')}>
        <Input
          fullWidth
          autoComplete="off"
          placeholder="https://cap.example.com"
          value={capjs.api_endpoint}
          onChange={(event) => patch({ api_endpoint: event.target.value })}
        />
      </Row>
      <p className="text-[11px] leading-relaxed text-muted">{t('securityCaptchaCapHint')}</p>
      <Row label={t('securityCaptchaCapWidgetURL')}>
        <Input
          fullWidth
          autoComplete="off"
          placeholder={defaultWidgetURL}
          value={capjs.widget_url}
          onChange={(event) => patch({ widget_url: event.target.value })}
        />
      </Row>
      <Row label={t('securityCaptchaCapWasmURL')}>
        <Input
          fullWidth
          autoComplete="off"
          placeholder={defaultWasmURL}
          value={capjs.wasm_url}
          onChange={(event) => patch({ wasm_url: event.target.value })}
        />
      </Row>
      <Row label={t('securityCaptchaCapHashWXURL')}>
        <Input
          fullWidth
          autoComplete="off"
          placeholder={defaultHashWXURL}
          value={capjs.hashwx_url}
          onChange={(event) => patch({ hashwx_url: event.target.value })}
        />
      </Row>
      <div className="flex items-start justify-between gap-3 pt-1">
        <p className="text-[11px] leading-relaxed text-muted">
          {t('securityCaptchaCapAssetsHint')}
        </p>
        <Button
          size="sm"
          variant="secondary"
          isDisabled={starting}
          onPress={() => void startTest()}
        >
          {starting ? <Spinner size="sm" /> : <Play className="size-3.5" aria-hidden />}
          {t('securityCaptchaTest')}
        </Button>
      </div>
      <Modal isOpen={!!test} onOpenChange={(open) => !open && closeTest()}>
        <Modal.Backdrop>
          <Modal.Container>
            <Modal.Dialog className="max-w-[440px] gap-3">
              <Modal.CloseTrigger aria-label={t('close')} {...hoverTitle(t('close'))} />
              <Modal.Header>
                <Modal.Heading>{t('securityCaptchaTestTitle')}</Modal.Heading>
              </Modal.Header>
              {test ? (
                <div className="space-y-2.5">
                  <div className="relative overflow-hidden rounded-lg border border-border bg-surface">
                    <iframe
                      key={test.id}
                      ref={iframeRef}
                      src={test.url}
                      title={t('securityCaptchaTestTitle')}
                      className="h-[260px] w-full border-0"
                      onLoad={() =>
                        setTest((prev) =>
                          prev && prev.id === test.id && prev.status === 'loading'
                            ? { ...prev, status: 'ready' }
                            : prev,
                        )
                      }
                    />
                    {test.status === 'loading' ? (
                      <div className="absolute inset-0 flex items-center justify-center bg-surface/80">
                        <Spinner />
                      </div>
                    ) : null}
                  </div>
                  <p className="text-[11.5px] leading-relaxed text-muted">
                    {t('securityCaptchaTestDesc')}
                  </p>
                  <div
                    className={
                      test.status === 'success'
                        ? 'flex items-center gap-2 text-[12px] font-medium text-success'
                        : test.status === 'error'
                          ? 'flex items-center gap-2 text-[12px] font-medium text-danger'
                          : 'flex items-center gap-2 text-[12px] text-muted'
                    }
                  >
                    {test.status === 'verifying' ? <Spinner size="sm" /> : null}
                    <span>{statusText}</span>
                  </div>
                </div>
              ) : null}
            </Modal.Dialog>
          </Modal.Container>
        </Modal.Backdrop>
      </Modal>
    </div>
  )
}
