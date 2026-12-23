import {
  Button,
  Chip,
  Input,
  Label,
  Modal,
  Skeleton,
  Spinner,
  Switch,
  TextArea,
  TextField,
  toast,
} from '@heroui/react'
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { Bot, ChevronDown, FlaskConical, Pencil, Plus, ScrollText, Trash2 } from 'lucide-react'
import { useMemo, useState, type ReactNode } from 'react'
import { EmptyState } from '@/components/ui/EmptyState'
import { PageHeader } from '@/components/ui/PageHeader'
import { QueryError } from '@/components/ui/QueryError'
import { SelectField } from '@/components/ui/SelectField'
import { useConfirm } from '@/components/ui/confirm'
import {
  aiAgentApi,
  type AgentContextMode,
  type AgentTriggerMode,
  type AIAgent,
  type AIAgentLog,
  type AIAgentPreview,
  type AIAgentSave,
} from '@/lib/ai-agents'
import { errorMessage } from '@/lib/api'
import { getLocale, t } from '@/lib/i18n'
import { hoverTitle } from '@/lib/hover-title'

const TRIGGER_MODES: AgentTriggerMode[] = ['mention', 'auto', 'reply']
const CONTEXT_MODES: AgentContextMode[] = ['thread', 'page', 'both', 'none']
const API_TYPES = [
  '',
  'responses',
  'chat_completions',
  'anthropic_messages',
  'deepseek_json_output',
]

const parseLines = (value: string) =>
  value
    .split(/[\n,;]/)
    .map((line) => line.trim())
    .filter(Boolean)

const lines = (values: string[]) => values.join('\n')

function triggerLabel(mode: AgentTriggerMode) {
  if (mode === 'auto') return t('agentTriggerAuto')
  if (mode === 'reply') return t('agentTriggerReply')
  return t('agentTriggerMention')
}

function contextLabel(mode: AgentContextMode) {
  if (mode === 'page') return t('agentContextPage')
  if (mode === 'both') return t('agentContextBoth')
  if (mode === 'none') return t('agentContextNone')
  return t('agentContextThread')
}

function statusLabel(status: string) {
  switch (status) {
    case 'success':
      return t('agentStatusSuccess')
    case 'error':
      return t('agentStatusError')
    case 'rate_limited':
      return t('agentStatusRateLimited')
    case 'out_of_scope':
      return t('agentStatusOutOfScope')
    case 'round_limit':
      return t('agentStatusRoundLimit')
    default:
      return t('agentStatusSkipped')
  }
}

function statusColor(status: string): 'success' | 'danger' | 'warning' | 'default' {
  if (status === 'success') return 'success'
  if (status === 'error') return 'danger'
  if (status === 'rate_limited' || status === 'out_of_scope' || status === 'round_limit') {
    return 'warning'
  }
  return 'default'
}

function scopeSummary(agent: AIAgent) {
  return t('agentScopeSummary', {
    sites: agent.site_names.length ? agent.site_names.join(', ') : t('agentScopeAllSites'),
    paths: agent.path_patterns.length ? agent.path_patterns.join(', ') : t('agentScopeAllPaths'),
  })
}

export function AgentsPage() {
  const queryClient = useQueryClient()
  const confirm = useConfirm()
  const [editor, setEditor] = useState<{ open: boolean; agent?: AIAgent }>({ open: false })

  const listQuery = useQuery({ queryKey: ['ai-agents'], queryFn: aiAgentApi.list })
  const logsQuery = useQuery({
    queryKey: ['ai-agent-logs'],
    queryFn: () => aiAgentApi.logs({ limit: 12 }),
  })

  const agents = listQuery.data?.agents ?? []
  const logs = logsQuery.data?.logs ?? []

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ['ai-agents'] })
    void queryClient.invalidateQueries({ queryKey: ['ai-agent-logs'] })
  }

  const remove = useMutation({
    mutationFn: (id: number) => aiAgentApi.remove(id),
    onSuccess: refresh,
    onError: (error) => toast.danger(errorMessage(error)),
  })

  return (
    <div className="space-y-4 md:space-y-5">
      <PageHeader
        title={t('navAgents')}
        description={t('agentManageDesc')}
        actions={
          <Button size="sm" variant="primary" onPress={() => setEditor({ open: true })}>
            <Plus className="size-4" aria-hidden />
            {t('agentCreate')}
          </Button>
        }
      />

      {listQuery.data && (!listQuery.data.enabled || !listQuery.data.ready) ? (
        <div className="rounded-xl border border-warning/30 bg-warning/10 px-3 py-2 text-[12px] leading-snug">
          <p className="font-medium text-warning">
            {!listQuery.data.enabled ? t('agentMasterOff') : t('agentNotReady')}
          </p>
          <Link
            to="/settings"
            className="mt-1 inline-block text-accent underline-offset-2 hover:underline"
          >
            {t('agentGoSettings')}
          </Link>
        </div>
      ) : null}

      {listQuery.isError ? (
        <QueryError
          description={errorMessage(listQuery.error)}
          onRetry={() => void listQuery.refetch()}
          retrying={listQuery.isFetching}
        />
      ) : listQuery.isPending ? (
        <div className="space-y-2">
          {Array.from({ length: 3 }).map((_, index) => (
            <Skeleton key={index} className="h-24 rounded-xl" />
          ))}
        </div>
      ) : agents.length ? (
        <div className="space-y-2">
          {agents.map((agent) => (
            <div key={agent.id} className="rounded-xl border border-border bg-surface p-3">
              <div className="flex items-start gap-2.5">
                <span className="mt-0.5 grid size-9 shrink-0 place-items-center rounded-[10px] bg-accent/10 text-accent">
                  <Bot className="size-4" aria-hidden />
                </span>
                <div className="min-w-0 flex-1">
                  <div className="flex flex-wrap items-center gap-1.5">
                    <span className="truncate text-[14px] font-semibold">{agent.name}</span>
                    <Chip size="sm" variant="soft" color={agent.enabled ? 'success' : 'default'}>
                      {agent.enabled ? t('agentEnabled') : t('agentDisabled')}
                    </Chip>
                    <Chip size="sm" variant="soft">
                      {triggerLabel(agent.trigger_mode)}
                    </Chip>
                    {agent.draft ? (
                      <Chip size="sm" variant="soft" color="warning">
                        {t('agentDraft')}
                      </Chip>
                    ) : null}
                  </div>
                  <p className="mt-1 break-words text-[12px] leading-snug text-muted">
                    {scopeSummary(agent)}
                  </p>
                  <p className="mt-0.5 break-all text-[11px] text-muted">
                    {agent.email} · {agent.model || t('agentModel')} · {t('agentMaxContext')}:{' '}
                    {agent.max_context_messages} · {contextLabel(agent.context_mode)}
                  </p>
                  {agent.out_of_scope_reply ? (
                    <p className="mt-1 line-clamp-2 text-[11px] text-muted/80">
                      {t('agentOutOfScopeReply')}: {agent.out_of_scope_reply}
                    </p>
                  ) : null}
                </div>
              </div>
              <div className="mt-2 flex items-center justify-end gap-0.5 border-t border-border/60 pt-2">
                <Button size="sm" variant="ghost" onPress={() => setEditor({ open: true, agent })}>
                  <Pencil className="size-3.5" aria-hidden />
                  {t('edit')}
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  className="text-danger"
                  isDisabled={remove.isPending}
                  onPress={async () => {
                    const ok = await confirm({
                      title: t('agentDeleteConfirm', { name: agent.name }),
                      danger: true,
                    })
                    if (ok) remove.mutate(agent.id)
                  }}
                >
                  <Trash2 className="size-3.5" aria-hidden />
                  {t('delete')}
                </Button>
              </div>
            </div>
          ))}
        </div>
      ) : (
        <EmptyState
          icon={Bot}
          title={t('agentEmptyTitle')}
          description={t('agentEmptyDesc')}
          action={
            <Button size="sm" variant="secondary" onPress={() => setEditor({ open: true })}>
              <Plus className="size-4" aria-hidden />
              {t('agentCreate')}
            </Button>
          }
        />
      )}

      <AgentLogs
        logs={logs}
        loading={logsQuery.isPending}
        error={logsQuery.isError ? errorMessage(logsQuery.error) : ''}
        retrying={logsQuery.isFetching}
        onRetry={() => void logsQuery.refetch()}
      />

      <AgentEditorDialog
        isOpen={editor.open}
        agent={editor.agent}
        onClose={() => setEditor({ open: false })}
        onSaved={refresh}
      />
    </div>
  )
}

function AgentLogs({
  logs,
  loading,
  error,
  retrying,
  onRetry,
}: {
  logs: AIAgentLog[]
  loading: boolean
  error?: string
  retrying?: boolean
  onRetry?: () => void
}) {
  return (
    <section className="space-y-2">
      <div className="flex items-center gap-1.5 text-[12px] font-medium text-muted">
        <ScrollText className="size-3.5" aria-hidden />
        {t('agentLogs')}
      </div>
      {error ? (
        <QueryError compact description={error} retrying={retrying} onRetry={onRetry} />
      ) : loading ? (
        <Skeleton className="h-16 rounded-xl" />
      ) : logs.length ? (
        <div className="overflow-hidden rounded-xl border border-border bg-surface">
          {logs.map((log, index) => (
            <div
              key={log.id}
              className={`flex items-start gap-2 px-3 py-2 ${index ? 'border-t border-border' : ''}`}
            >
              <Chip size="sm" variant="soft" color={statusColor(log.status)}>
                {statusLabel(log.status)}
              </Chip>
              <div className="min-w-0 flex-1">
                <p className="truncate text-[12px] font-medium">
                  {log.agent_name || `#${log.agent_id}`} · {log.page_url || log.page_key}
                </p>
                <p className="line-clamp-2 text-[11px] text-muted">
                  {log.error || log.response || log.trigger}
                </p>
              </div>
              <span className="shrink-0 text-[10.5px] tabular-nums text-muted">
                {log.created_at ? new Date(log.created_at).toLocaleString(getLocale()) : ''}
              </span>
            </div>
          ))}
        </div>
      ) : (
        <p className="rounded-xl border border-dashed border-border px-3 py-4 text-center text-[12px] text-muted">
          {t('agentLogsEmpty')}
        </p>
      )}
    </section>
  )
}

interface AgentForm {
  name: string
  email: string
  link: string
  enabled: boolean
  priority: number
  sitesText: string
  pathsText: string
  outOfScopeReply: string
  triggerMode: AgentTriggerMode
  wakeText: string
  prompt: string
  contentSelector: string
  excludeText: string
  contextMode: AgentContextMode
  maxContextMessages: number
  maxRounds: number
  maxPageChars: number
  maxReplyChars: number
  draft: boolean
  apiType: string
  baseURL: string
  apiKey: string
  clearAPIKey: boolean
  model: string
  maxTokens: number
  disableThinking: boolean
  dailyLimit: number
  userHourlyLimit: number
  rateLimitMessage: string
}

function initialForm(agent?: AIAgent): AgentForm {
  return {
    name: agent?.name ?? '',
    email: agent?.email ?? '',
    link: agent?.link ?? '',
    enabled: agent?.enabled ?? true,
    priority: agent?.priority ?? 0,
    sitesText: lines(agent?.site_names ?? []),
    pathsText: lines(agent?.path_patterns ?? []),
    outOfScopeReply: agent?.out_of_scope_reply ?? '',
    triggerMode: agent?.trigger_mode ?? 'mention',
    wakeText: lines(agent?.wake_words ?? []),
    prompt: agent?.prompt ?? '',
    contentSelector: agent?.content_selector ?? '',
    excludeText: lines(agent?.exclude_selectors ?? []),
    contextMode: agent?.context_mode ?? 'thread',
    maxContextMessages: agent?.max_context_messages ?? 10,
    maxRounds: agent?.max_rounds ?? 10,
    maxPageChars: agent?.max_page_chars ?? 12000,
    maxReplyChars: agent?.max_reply_chars ?? 300,
    draft: agent?.draft ?? false,
    apiType: agent?.api_type ?? '',
    baseURL: agent?.base_url ?? '',
    apiKey: '',
    clearAPIKey: false,
    model: agent?.model ?? '',
    maxTokens: agent?.max_tokens ?? 512,
    disableThinking: agent?.disable_thinking ?? true,
    dailyLimit: agent?.daily_limit ?? 40,
    userHourlyLimit: agent?.user_hourly_limit ?? 5,
    rateLimitMessage: agent?.rate_limit_message ?? '',
  }
}

function AgentEditorDialog({
  isOpen,
  agent,
  onClose,
  onSaved,
}: {
  isOpen: boolean
  agent?: AIAgent
  onClose: () => void
  onSaved: () => void
}) {
  return (
    <Modal isOpen={isOpen} onOpenChange={(open) => !open && onClose()}>
      <Modal.Backdrop>
        <Modal.Container>
          <Modal.Dialog className="max-h-[86vh] gap-3">
            <Modal.CloseTrigger aria-label={t('close')} {...hoverTitle(t('close'))} />
            <Modal.Header>
              <Modal.Heading>{agent ? t('agentEdit') : t('agentCreate')}</Modal.Heading>
            </Modal.Header>
            {isOpen ? (
              <AgentFormView
                key={agent?.id ?? 'new'}
                agent={agent}
                onClose={onClose}
                onSaved={onSaved}
              />
            ) : null}
          </Modal.Dialog>
        </Modal.Container>
      </Modal.Backdrop>
    </Modal>
  )
}

function AgentFormView({
  agent,
  onClose,
  onSaved,
}: {
  agent?: AIAgent
  onClose: () => void
  onSaved: () => void
}) {
  const isCreate = !agent
  const [form, setForm] = useState<AgentForm>(() => initialForm(agent))
  const [saving, setSaving] = useState(false)
  const [testURL, setTestURL] = useState('')
  const [testSite, setTestSite] = useState('')
  const [testing, setTesting] = useState(false)
  const [preview, setPreview] = useState<AIAgentPreview | null>(null)

  const set = <K extends keyof AgentForm>(key: K, value: AgentForm[K]) =>
    setForm((prev) => ({ ...prev, [key]: value }))

  const scope = useMemo(
    () =>
      t('agentScopeSummary', {
        sites: form.sitesText.trim()
          ? form.sitesText
              .split(/[\n,;]/)
              .filter(Boolean)
              .join(', ')
          : t('agentScopeAllSites'),
        paths: form.pathsText.trim()
          ? form.pathsText
              .split(/[\n,;]/)
              .filter(Boolean)
              .join(', ')
          : t('agentScopeAllPaths'),
      }),
    [form.sitesText, form.pathsText],
  )

  const submit = async () => {
    if (!form.name.trim() || !form.email.trim()) {
      toast.danger(t('agentSaveFailed'))
      return
    }
    const body: AIAgentSave = {
      name: form.name.trim(),
      email: form.email.trim(),
      link: form.link.trim(),
      enabled: form.enabled,
      priority: Number(form.priority) || 0,
      site_names: parseLines(form.sitesText),
      path_patterns: parseLines(form.pathsText),
      out_of_scope_reply: form.outOfScopeReply.trim(),
      trigger_mode: form.triggerMode,
      wake_words: parseLines(form.wakeText),
      prompt: form.prompt,
      content_selector: form.contentSelector.trim(),
      exclude_selectors: parseLines(form.excludeText),
      context_mode: form.contextMode,
      max_context_messages: Number(form.maxContextMessages) || 0,
      max_rounds: Number(form.maxRounds) || 0,
      max_page_chars: Number(form.maxPageChars) || 0,
      max_reply_chars: Number(form.maxReplyChars) || 0,
      draft: form.draft,
      api_type: form.apiType,
      base_url: form.baseURL.trim(),
      api_key: form.apiKey,
      clear_api_key: form.clearAPIKey,
      model: form.model.trim(),
      max_tokens: Number(form.maxTokens) || 0,
      disable_thinking: form.disableThinking,
      daily_limit: Number(form.dailyLimit) || 0,
      user_hourly_limit: Number(form.userHourlyLimit) || 0,
      rate_limit_message: form.rateLimitMessage.trim(),
    }
    setSaving(true)
    try {
      if (isCreate) await aiAgentApi.create(body)
      else await aiAgentApi.update(agent.id, body)
      toast.success(t('agentSaved'))
      onSaved()
      onClose()
    } catch (error) {
      toast.danger(`${t('agentSaveFailed')}: ${errorMessage(error)}`)
    } finally {
      setSaving(false)
    }
  }

  const runTest = async () => {
    if (!agent || !testURL.trim()) return
    setTesting(true)
    setPreview(null)
    try {
      setPreview(
        await aiAgentApi.test(agent.id, { url: testURL.trim(), site_name: testSite.trim() }),
      )
    } catch (error) {
      toast.danger(errorMessage(error))
    } finally {
      setTesting(false)
    }
  }

  return (
    <form
      className="min-h-0 space-y-4 overflow-y-auto px-1 pb-1"
      onSubmit={(event) => {
        event.preventDefault()
        void submit()
      }}
    >
      <div className="rounded-lg border border-accent/20 bg-accent/5 px-3 py-2">
        <p className="text-[10.5px] font-medium uppercase tracking-wide text-accent">
          {t('agentScope')}
        </p>
        <p className="mt-0.5 break-words text-[12px] font-medium">{scope}</p>
        <p className="mt-0.5 text-[11px] text-muted">
          {form.outOfScopeReply.trim() ? t('agentOutOfScopeReply') : t('agentOutOfScopeSilent')}
        </p>
        {form.triggerMode === 'auto' && (!form.sitesText.trim() || !form.pathsText.trim()) ? (
          <p className="mt-1 text-[11px] font-medium text-warning">
            {t('agentAutoAllScopeWarning')}
          </p>
        ) : null}
      </div>

      <Section title={t('agentBasic')}>
        <div className="grid grid-cols-2 gap-2">
          <TextField className="col-span-2">
            <Label className="text-[12px] text-muted">{t('agentName')}</Label>
            <Input value={form.name} onChange={(event) => set('name', event.target.value)} />
          </TextField>
          <TextField className="col-span-2">
            <Label className="text-[12px] text-muted">{t('agentEmail')}</Label>
            <Input
              type="email"
              value={form.email}
              onChange={(event) => set('email', event.target.value)}
            />
          </TextField>
          <TextField className="col-span-2">
            <Label className="text-[12px] text-muted">{t('agentLink')}</Label>
            <Input value={form.link} onChange={(event) => set('link', event.target.value)} />
          </TextField>
          <div className="col-span-2 flex items-center justify-between rounded-lg bg-surface-secondary/50 px-2.5 py-2">
            <span className="text-[12px] text-muted">{t('agentEnabled')}</span>
            <Switch
              isSelected={form.enabled}
              aria-label={t('agentEnabled')}
              onChange={(value) => set('enabled', value)}
            >
              <Switch.Content>
                <Switch.Control>
                  <Switch.Thumb />
                </Switch.Control>
              </Switch.Content>
            </Switch>
          </div>
        </div>
      </Section>

      <Section title={t('agentScope')} description={t('agentScopeDesc')}>
        <Field label={t('agentSites')} hint={t('agentSitesHint')}>
          <TextArea
            value={form.sitesText}
            rows={2}
            className="font-mono text-[12px]"
            placeholder="Blog"
            onChange={(event) => set('sitesText', event.target.value)}
          />
        </Field>
        <Field label={t('agentPaths')} hint={t('agentPathsHint')}>
          <TextArea
            value={form.pathsText}
            rows={3}
            className="font-mono text-[12px]"
            placeholder={'/post/*\n/docs/**'}
            onChange={(event) => set('pathsText', event.target.value)}
          />
        </Field>
        <Field label={t('agentTriggerMode')}>
          <SelectField
            value={form.triggerMode}
            onChange={(value) => set('triggerMode', value as AgentTriggerMode)}
            options={TRIGGER_MODES.map((mode) => ({ value: mode, label: triggerLabel(mode) }))}
          />
        </Field>
        <Field
          label={t('agentWakeWords')}
          hint={t('agentWakeWordsHint').replace('{name}', form.name || 'name')}
        >
          <TextArea
            value={form.wakeText}
            rows={2}
            className="font-mono text-[12px]"
            placeholder="@小助手"
            onChange={(event) => set('wakeText', event.target.value)}
          />
        </Field>
        <Field label={t('agentOutOfScopeReply')} hint={t('agentOutOfScopeReplyHint')}>
          <TextArea
            value={form.outOfScopeReply}
            rows={2}
            placeholder={t('agentOutOfScopeSilent')}
            onChange={(event) => set('outOfScopeReply', event.target.value)}
          />
        </Field>
      </Section>

      <Section title={t('agentBehavior')}>
        <Field label={t('agentPrompt')} hint={t('agentPromptHint')}>
          <TextArea
            value={form.prompt}
            rows={5}
            className="text-[12px]"
            onChange={(event) => set('prompt', event.target.value)}
          />
        </Field>
        <Field label={t('agentContentSelector')} hint={t('agentContentSelectorHint')}>
          <Input
            value={form.contentSelector}
            placeholder="article, .post-content"
            onChange={(event) => set('contentSelector', event.target.value)}
          />
        </Field>
      </Section>

      <AdvancedSection>
        <Section title={t('agentRouting')} flat>
          <Field label={t('agentPriority')} hint={t('agentPriorityHint')}>
            <Input
              type="number"
              value={String(form.priority)}
              onChange={(event) => set('priority', Number(event.target.value))}
            />
          </Field>
        </Section>

        <Section title={t('agentContent')} flat>
          <Field label={t('agentExcludeSelectors')} hint={t('agentExcludeSelectorsHint')}>
            <TextArea
              value={form.excludeText}
              rows={2}
              className="font-mono text-[12px]"
              placeholder={'nav\n.sidebar\n.advert'}
              onChange={(event) => set('excludeText', event.target.value)}
            />
          </Field>
          <Field label={t('agentMaxPageChars')}>
            <Input
              type="number"
              value={String(form.maxPageChars)}
              onChange={(event) => set('maxPageChars', Number(event.target.value))}
            />
          </Field>
        </Section>

        <Section title={t('agentContext')} flat>
          <Field label={t('agentContextMode')}>
            <SelectField
              value={form.contextMode}
              onChange={(value) => set('contextMode', value as AgentContextMode)}
              options={CONTEXT_MODES.map((mode) => ({ value: mode, label: contextLabel(mode) }))}
            />
          </Field>
          <div className="grid grid-cols-2 gap-2">
            <Field label={t('agentMaxContext')}>
              <Input
                type="number"
                value={String(form.maxContextMessages)}
                onChange={(event) => set('maxContextMessages', Number(event.target.value))}
              />
            </Field>
            <Field label={t('agentMaxRounds')} hint={t('agentMaxRoundsHint')}>
              <Input
                type="number"
                value={String(form.maxRounds)}
                onChange={(event) => set('maxRounds', Number(event.target.value))}
              />
            </Field>
          </div>
          <Field label={t('agentMaxReplyChars')}>
            <Input
              type="number"
              value={String(form.maxReplyChars)}
              onChange={(event) => set('maxReplyChars', Number(event.target.value))}
            />
          </Field>
          <Switch isSelected={form.draft} onChange={(value) => set('draft', value)}>
            <Switch.Content>
              <Switch.Control>
                <Switch.Thumb />
              </Switch.Control>
              {t('agentDraft')}
            </Switch.Content>
          </Switch>
          <p className="text-[11px] text-muted">{t('agentDraftHint')}</p>
        </Section>

        <Section title={t('agentModel')} flat>
          <Field label={t('agentAPIType')}>
            <SelectField
              value={form.apiType}
              onChange={(value) => set('apiType', value)}
              options={API_TYPES.map((value) => ({
                value,
                label: value || t('agentAPITypeDefault'),
              }))}
            />
          </Field>
          <Field label={t('agentBaseURL')}>
            <Input
              value={form.baseURL}
              placeholder="https://api.openai.com/v1"
              onChange={(event) => set('baseURL', event.target.value)}
            />
          </Field>
          <Field
            label={t('agentAPIKey')}
            hint={agent?.api_key_set ? t('agentAPIKeyHint') : undefined}
          >
            <Input
              type="password"
              value={form.apiKey}
              placeholder={agent?.api_key_set ? '••••••••' : ''}
              autoComplete="new-password"
              onChange={(event) => set('apiKey', event.target.value)}
            />
          </Field>
          {agent?.api_key_set ? (
            <label className="flex items-center gap-2 text-[12px] text-muted">
              <input
                type="checkbox"
                checked={form.clearAPIKey}
                onChange={(event) => set('clearAPIKey', event.target.checked)}
              />
              {t('agentClearAPIKey')}
            </label>
          ) : null}
          <Field label={t('agentModelName')}>
            <Input
              value={form.model}
              placeholder="gpt-4.1-mini"
              onChange={(event) => set('model', event.target.value)}
            />
          </Field>
          <div className="grid grid-cols-2 gap-2">
            <Field label={t('agentMaxTokens')}>
              <Input
                type="number"
                value={String(form.maxTokens)}
                onChange={(event) => set('maxTokens', Number(event.target.value))}
              />
            </Field>
            <div className="flex items-end pb-2">
              <Switch
                isSelected={form.disableThinking}
                onChange={(value) => set('disableThinking', value)}
              >
                <Switch.Content>
                  <Switch.Control>
                    <Switch.Thumb />
                  </Switch.Control>
                  {t('agentDisableThinking')}
                </Switch.Content>
              </Switch>
            </div>
          </div>
        </Section>

        <Section title={t('agentLimits')} flat>
          <div className="grid grid-cols-2 gap-2">
            <Field label={t('agentDailyLimit')}>
              <Input
                type="number"
                value={String(form.dailyLimit)}
                onChange={(event) => set('dailyLimit', Number(event.target.value))}
              />
            </Field>
            <Field label={t('agentUserHourlyLimit')}>
              <Input
                type="number"
                value={String(form.userHourlyLimit)}
                onChange={(event) => set('userHourlyLimit', Number(event.target.value))}
              />
            </Field>
          </div>
          <Field label={t('agentRateLimitMessage')}>
            <TextArea
              value={form.rateLimitMessage}
              rows={2}
              onChange={(event) => set('rateLimitMessage', event.target.value)}
            />
          </Field>
        </Section>
      </AdvancedSection>

      <Section title={t('agentTest')} description={t('agentTestHint')}>
        {agent ? (
          <>
            <div className="grid grid-cols-2 gap-2">
              <Field label={t('agentTestURL')} className="col-span-2">
                <Input
                  value={testURL}
                  placeholder="https://blog.example.com/post/hello"
                  onChange={(event) => setTestURL(event.target.value)}
                />
              </Field>
              <Field label={t('agentTestSite')}>
                <Input value={testSite} onChange={(event) => setTestSite(event.target.value)} />
              </Field>
              <div className="flex items-end pb-1">
                <Button
                  size="sm"
                  variant="secondary"
                  isDisabled={testing || !testURL.trim()}
                  onPress={() => void runTest()}
                >
                  {testing ? (
                    <Spinner size="sm" />
                  ) : (
                    <FlaskConical className="size-3.5" aria-hidden />
                  )}
                  {t('agentTestRun')}
                </Button>
              </div>
            </div>
            {preview ? (
              <div className="space-y-1 rounded-lg bg-surface-secondary/60 p-2.5 text-[11.5px]">
                <div className="flex flex-wrap items-center gap-1.5">
                  <Chip size="sm" variant="soft" color={preview.in_scope ? 'success' : 'warning'}>
                    {preview.in_scope ? t('agentTestInside') : t('agentTestOutside')}
                  </Chip>
                  <span className="font-mono">{preview.path}</span>
                </div>
                <p className="text-muted">{preview.scope_reason}</p>
                <p className="text-muted">
                  {t('agentTestSelector')}:{' '}
                  <span className="font-mono">{preview.selector || '—'}</span> ·{' '}
                  {preview.text_length}
                </p>
                {preview.error ? <p className="text-danger">{preview.error}</p> : null}
                {preview.text ? (
                  <pre className="max-h-40 overflow-auto whitespace-pre-wrap break-words rounded bg-surface p-2 text-[11px]">
                    {preview.text}
                  </pre>
                ) : (
                  <p className="text-muted">{t('agentTestEmpty')}</p>
                )}
              </div>
            ) : null}
          </>
        ) : (
          <p className="text-[11.5px] text-muted">{t('agentTestAfterSave')}</p>
        )}
      </Section>

      <div className="sticky bottom-0 flex items-center justify-end gap-2 border-t border-border bg-surface/95 py-2 backdrop-blur">
        <Button size="sm" variant="ghost" onPress={onClose} isDisabled={saving}>
          {t('cancel')}
        </Button>
        <Button size="sm" variant="primary" type="submit" isDisabled={saving}>
          {saving ? <Spinner size="sm" /> : null}
          {t('save')}
        </Button>
      </div>
    </form>
  )
}

function Section({
  title,
  description,
  children,
  flat = false,
}: {
  title: string
  description?: string
  children: ReactNode
  flat?: boolean
}) {
  return (
    <section
      className={flat ? 'space-y-2' : 'space-y-2 rounded-xl border border-border bg-surface p-3'}
    >
      <div>
        <h3 className="text-[13px] font-semibold">{title}</h3>
        {description ? <p className="mt-0.5 text-[11px] text-muted">{description}</p> : null}
      </div>
      <div className="space-y-2">{children}</div>
    </section>
  )
}

function AdvancedSection({ children }: { children: ReactNode }) {
  return (
    <details className="group rounded-xl border border-border bg-surface">
      <summary className="flex cursor-pointer list-none items-center justify-between gap-2 px-3 py-2.5 [&::-webkit-details-marker]:hidden">
        <div>
          <h3 className="text-[13px] font-semibold">{t('agentAdvanced')}</h3>
          <p className="mt-0.5 text-[11px] text-muted">{t('agentAdvancedHint')}</p>
        </div>
        <ChevronDown
          className="size-4 shrink-0 text-muted transition-transform group-open:rotate-180"
          aria-hidden
        />
      </summary>
      <div className="space-y-4 border-t border-border p-3">{children}</div>
    </details>
  )
}

function Field({
  label,
  hint,
  className,
  children,
}: {
  label: string
  hint?: string
  className?: string
  children: ReactNode
}) {
  return (
    <div className={className}>
      <p className="mb-1 text-[11.5px] font-medium text-muted">{label}</p>
      {children}
      {hint ? <p className="mt-0.5 text-[10.5px] leading-snug text-muted/80">{hint}</p> : null}
    </div>
  )
}
