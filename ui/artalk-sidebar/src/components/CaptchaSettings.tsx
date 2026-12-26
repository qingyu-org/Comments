import { Input } from '@heroui/react'
import { Row, Section, ToggleRow } from '@/components/security/Section'
import { SelectField } from '@/components/ui/SelectField'
import { t } from '@/lib/i18n'
import { CAPTCHA_TYPES, type CaptchaConfig, type ProviderKeys } from '@/lib/security'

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
    return (
      <div className="space-y-1.5 border-t border-border pt-2">
        <Row label={t('securityCaptchaKeyID')}>
          <Input
            fullWidth
            autoComplete="off"
            value={captcha.capjs.key_id}
            onChange={(event) =>
              onChange({ capjs: { ...captcha.capjs, key_id: event.target.value } })
            }
          />
        </Row>
        <Row label={t('securityCaptchaSecretKey')}>
          <Input
            fullWidth
            type="password"
            autoComplete="off"
            value={captcha.capjs.secret_key}
            onChange={(event) =>
              onChange({ capjs: { ...captcha.capjs, secret_key: event.target.value } })
            }
          />
        </Row>
        <Row label={t('securityCaptchaEndpoint')}>
          <Input
            fullWidth
            autoComplete="off"
            placeholder="https://cap.example.com"
            value={captcha.capjs.api_endpoint}
            onChange={(event) =>
              onChange({ capjs: { ...captcha.capjs, api_endpoint: event.target.value } })
            }
          />
        </Row>
        <p className="text-[11px] leading-relaxed text-muted">{t('securityCaptchaCapHint')}</p>
      </div>
    )
  }

  return null
}
