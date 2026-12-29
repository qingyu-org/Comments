import { Button, Input, Skeleton, TextArea, toast } from '@heroui/react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import { AlertTriangle, Save } from 'lucide-react'
import { useEffect, useState } from 'react'
import { CaptchaSettings } from '@/components/CaptchaSettings'
import { PageHeader } from '@/components/ui/PageHeader'
import { QueryError } from '@/components/ui/QueryError'
import { api, errorMessage } from '@/lib/api'
import {
  consoleInitial,
  consoleName,
  consoleStore,
  DEFAULT_CONSOLE_NAME,
  type ConsoleSettings,
} from '@/lib/console'
import { t } from '@/lib/i18n'
import { securityApi, type CaptchaConfig } from '@/lib/security'

const CODE_CLASS = 'font-mono text-[12px] leading-relaxed'
const QUERY_KEY = ['console-settings']
const CAPTCHA_QUERY_KEY = ['security-config']

const emptyConsole = (): ConsoleSettings => ({
  name: '',
  icon: '',
  description: '',
  css: '',
  js: '',
})

/** The API always returns every provider block; fill in what an older server omitted. */
function normalizeCaptcha(captcha: CaptchaConfig): CaptchaConfig {
  return {
    ...captcha,
    turnstile: captcha.turnstile ?? { site_key: '', secret_key: '' },
    recaptcha: captcha.recaptcha ?? { site_key: '', secret_key: '' },
    hcaptcha: captcha.hcaptcha ?? { site_key: '', secret_key: '' },
    geetest: captcha.geetest ?? { captcha_id: '', captcha_key: '' },
    capjs: {
      key_id: captcha.capjs?.key_id ?? '',
      secret_key: captcha.capjs?.secret_key ?? '',
      api_endpoint: captcha.capjs?.api_endpoint ?? '',
      widget_url: captcha.capjs?.widget_url ?? '',
      wasm_url: captcha.capjs?.wasm_url ?? '',
      hashwx_url: captcha.capjs?.hashwx_url ?? '',
    },
  }
}

function sameCaptcha(a: CaptchaConfig, b: CaptchaConfig): boolean {
  return JSON.stringify(normalizeCaptcha(a)) === JSON.stringify(normalizeCaptcha(b))
}

export function ConsolePage() {
  const queryClient = useQueryClient()

  const consoleQuery = useQuery({
    queryKey: QUERY_KEY,
    queryFn: () => api<ConsoleSettings>('/sidebar/console'),
  })
  const captchaQuery = useQuery({
    queryKey: CAPTCHA_QUERY_KEY,
    queryFn: securityApi.getConfig,
  })

  const [draft, setDraft] = useState<ConsoleSettings | null>(null)
  const [captcha, setCaptcha] = useState<CaptchaConfig | null>(null)
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (consoleQuery.data) setDraft(consoleQuery.data)
  }, [consoleQuery.data])

  useEffect(() => {
    if (captchaQuery.data) setCaptcha(normalizeCaptcha(captchaQuery.data.captcha))
  }, [captchaQuery.data])

  const value = draft ?? consoleQuery.data ?? null
  const patch = (next: Partial<ConsoleSettings>) =>
    setDraft((prev) => ({ ...(prev ?? consoleQuery.data ?? emptyConsole()), ...next }))
  const patchCaptcha = (next: Partial<CaptchaConfig>) =>
    setCaptcha((prev) => (prev ? { ...prev, ...next } : prev))

  const consoleDirty =
    !!value &&
    !!consoleQuery.data &&
    Object.keys(value).some((key) => {
      const field = key as keyof ConsoleSettings
      return (value[field] ?? '') !== (consoleQuery.data?.[field] ?? '')
    })

  const captchaDirty =
    !!captcha && !!captchaQuery.data && !sameCaptcha(captcha, captchaQuery.data.captcha)

  const savingBlocked = !value || !captcha || saving || (!consoleDirty && !captchaDirty)

  const save = async () => {
    if (!value || !captcha || saving) return
    setSaving(true)
    try {
      if (consoleDirty) {
        const result = await api<ConsoleSettings>('/sidebar/console', {
          method: 'PUT',
          body: value,
        })
        consoleStore.set({ ...value, ...result })
        queryClient.setQueryData(QUERY_KEY, { ...value, ...result })
      }
      if (captchaDirty) {
        const result = await securityApi.saveConfig({ captcha })
        queryClient.setQueryData(CAPTCHA_QUERY_KEY, result)
        setCaptcha(normalizeCaptcha(result.captcha))
      }
      toast.success(t('settingSaved'))
    } catch (error) {
      toast.danger(errorMessage(error) || t('opFailed'))
    } finally {
      setSaving(false)
    }
  }

  if (consoleQuery.isError || captchaQuery.isError) {
    return (
      <div className="space-y-4 md:space-y-5">
        <PageHeader title={t('navConsole')} description={t('consoleDesc')} />
        <QueryError
          description={errorMessage(consoleQuery.error ?? captchaQuery.error)}
          retrying={consoleQuery.isFetching || captchaQuery.isFetching}
          onRetry={() => {
            void consoleQuery.refetch()
            void captchaQuery.refetch()
          }}
        />
      </div>
    )
  }

  if (consoleQuery.isPending || captchaQuery.isPending || !value || !captcha) {
    return (
      <div className="space-y-4 md:space-y-5">
        <PageHeader title={t('navConsole')} description={t('consoleDesc')} />
        <Skeleton className="h-[188px] rounded-xl" />
        <Skeleton className="h-[220px] rounded-xl" />
      </div>
    )
  }

  return (
    <div className="space-y-4 md:space-y-5">
      <PageHeader
        title={t('navConsole')}
        description={t('consoleDesc')}
        actions={
          <Button
            size="sm"
            variant="primary"
            isDisabled={savingBlocked}
            onPress={() => void save()}
          >
            <Save className="size-4" aria-hidden />
            {t('apply')}
          </Button>
        }
      />

      <section className="rounded-xl border border-border bg-surface">
        <header className="flex items-start justify-between gap-2 px-3.5 pb-2 pt-3">
          <div className="min-w-0">
            <h2 className="text-[13.5px] font-semibold">{t('consoleBrand')}</h2>
            <p className="mt-0.5 text-[11.5px] leading-snug text-muted">{t('consoleBrandDesc')}</p>
          </div>
        </header>
        <div className="space-y-3 px-3.5 pb-3.5">
          <Preview name={value.name} icon={value.icon} description={value.description} />
          <Field label={t('consoleName')} hint={t('consoleNameHint')}>
            <Input
              value={value.name}
              onChange={(event) => patch({ name: event.target.value })}
              placeholder={DEFAULT_CONSOLE_NAME}
              maxLength={40}
              fullWidth
            />
          </Field>
          <Field label={t('consoleIcon')} hint={t('consoleIconHint')}>
            <Input
              value={value.icon}
              onChange={(event) => patch({ icon: event.target.value })}
              placeholder="https://example.com/logo.svg"
              fullWidth
              spellCheck={false}
            />
          </Field>
          <Field label={t('consoleDescription')} hint={t('consoleDescriptionHint')}>
            <TextArea
              value={value.description}
              onChange={(event) => patch({ description: event.target.value })}
              placeholder={t('loginPanelDesc')}
              rows={2}
              maxLength={300}
              fullWidth
            />
          </Field>
        </div>
      </section>

      <CaptchaSettings captcha={captcha} onChange={patchCaptcha} />

      <div className="flex items-start gap-2 rounded-xl border border-warning/30 bg-warning/10 px-3.5 py-2.5 text-[11.5px] leading-snug text-warning">
        <AlertTriangle className="mt-px size-3.5 shrink-0" aria-hidden />
        <p>{t('customTrustHint')}</p>
      </div>

      <CodeCard
        title={t('customCss')}
        hint={t('customCssHint')}
        counter={value.css.length}
        value={value.css}
        placeholder="/* :root { --accent: #0f766e; --control-radius: 4px; } */"
        rows={8}
        onChange={(css) => patch({ css })}
      />

      <CodeCard
        title={t('customJs')}
        hint={t('customJsHint')}
        counter={value.js.length}
        value={value.js}
        placeholder="// console.log('hello from the console')"
        rows={6}
        onChange={(js) => patch({ js })}
      />
    </div>
  )
}

function CodeCard({
  title,
  hint,
  counter,
  value,
  placeholder,
  rows,
  onChange,
}: {
  title: string
  hint: string
  counter: number
  value: string
  placeholder: string
  rows: number
  onChange: (value: string) => void
}) {
  return (
    <section className="rounded-xl border border-border bg-surface">
      <header className="flex items-start justify-between gap-2 px-3.5 pb-2 pt-3">
        <div className="min-w-0">
          <h2 className="text-[13.5px] font-semibold">{title}</h2>
          <p className="mt-0.5 text-[11.5px] leading-snug text-muted">{hint}</p>
        </div>
        <span className="shrink-0 pt-0.5 text-[10.5px] tabular-nums text-muted">
          {counter.toLocaleString()}
        </span>
      </header>
      <div className="px-3.5 pb-3.5">
        <TextArea
          value={value}
          onChange={(event) => onChange(event.target.value)}
          placeholder={placeholder}
          rows={rows}
          fullWidth
          spellCheck={false}
          autoCapitalize="off"
          autoCorrect="off"
          className={CODE_CLASS}
        />
      </div>
    </section>
  )
}

function Field({
  label,
  hint,
  children,
}: {
  label: string
  hint?: string
  children: React.ReactNode
}) {
  return (
    <label className="block space-y-1.5">
      <span className="block text-[12px] font-medium">{label}</span>
      {children}
      {hint && <span className="block text-[11px] leading-snug text-muted">{hint}</span>}
    </label>
  )
}

/** WYSIWYG of the sign-in page header, so the owner sees the effect before saving. */
function Preview({ name, icon, description }: Partial<ConsoleSettings>) {
  const settings = {
    name: name ?? '',
    icon: icon ?? '',
    description: description ?? '',
    css: '',
    js: '',
  }
  return (
    <div className="flex items-start gap-3 rounded-lg bg-default/60 p-3">
      <span className="grid size-10 shrink-0 place-items-center overflow-hidden rounded-xl bg-accent text-[15px] font-bold text-accent-foreground">
        {settings.icon ? (
          <img src={settings.icon} alt="" className="size-full object-cover" />
        ) : (
          consoleInitial(settings)
        )}
      </span>
      <div className="min-w-0 flex-1">
        <p className="truncate text-[13px] font-semibold">{consoleName(settings)}</p>
        <p className="mt-0.5 line-clamp-2 text-[11.5px] leading-snug text-muted">
          {settings.description.trim() || t('loginPanelDesc')}
        </p>
      </div>
    </div>
  )
}
