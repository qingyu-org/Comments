import { Button, Spinner, toast } from '@heroui/react'
import { Save } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import YAML from 'yaml'
import { PageHeader } from '@/components/ui/PageHeader'
import { QueryError } from '@/components/ui/QueryError'
import { SectionNav } from '@/components/ui/SectionNav'
import { OptionGroup } from '@/components/settings/OptionTree'
import { getArtalk } from '@/lib/artalk'
import { errorMessage } from '@/lib/api'
import { t } from '@/lib/i18n'
import settings, { type Settings } from '@/lib/settings'
import { buildSettingsGroups } from '@/lib/settings-groups'
import { cn } from '@/lib/utils'

export function SettingsPage() {
  const [tree, setTree] = useState<Settings | null>(null)
  const [selected, setSelected] = useState('')
  const [saving, setSaving] = useState(false)
  const [loadError, setLoadError] = useState('')
  const [reloadKey, setReloadKey] = useState(0)

  const groups = useMemo(() => (tree ? buildSettingsGroups(tree.getTree()) : []), [tree])
  const active = groups.find((group) => group.id === selected) ?? groups[0]

  useEffect(() => {
    let alive = true
    setLoadError('')

    Promise.all([
      getArtalk().ctx.getApi().settings.getSettingsTemplate('zh-CN'),
      getArtalk().ctx.getApi().settings.getSettings(),
    ])
      .then(([template, custom]) => {
        if (!alive) return
        const document = YAML.parseDocument(template.data.yaml)
        const instance = settings.init(document)
        settings.get().setCustoms(custom.data.yaml)
        settings.get().setEnvs(custom.data.envs)
        setTree(instance)
        const first = buildSettingsGroups(instance.getTree())[0]
        if (first) setSelected(first.id)
      })
      .catch((error) => {
        if (alive) setLoadError(errorMessage(error) || t('opFailed'))
      })

    return () => {
      alive = false
    }
  }, [reloadKey])

  const save = async () => {
    let yaml: string
    try {
      yaml = settings.get().getCustoms()?.toString() ?? ''
    } catch (error) {
      toast.danger(`${t('settingSaveFailed')}: ${errorMessage(error)}`)
      return
    }
    if (!yaml) {
      toast.danger(t('settingSaveFailed'))
      return
    }

    setSaving(true)
    try {
      await getArtalk().ctx.getApi().settings.applySettings({ yaml })
      toast.success(t('settingSaved'))
    } catch (error) {
      toast.danger(`${t('settingSaveFailed')}: ${errorMessage(error)}`)
    } finally {
      setSaving(false)
    }
  }

  return (
    <div className="space-y-4 md:space-y-5">
      <PageHeader
        title={t('navSettings')}
        description={t('settingNotice')}
        actions={
          <Button
            size="sm"
            variant="primary"
            isDisabled={!tree || saving}
            onPress={() => void save()}
          >
            {saving ? <Spinner size="sm" /> : <Save className="size-3.5" aria-hidden />}
            {t('apply')}
          </Button>
        }
      />

      {loadError ? (
        <QueryError description={loadError} onRetry={() => setReloadKey((key) => key + 1)} />
      ) : !tree ? (
        <div className="flex items-center justify-center gap-2 py-16 text-[12.5px] text-muted">
          <Spinner size="sm" />
          {t('refreshing')}
        </div>
      ) : (
        <div className="space-y-3 md:flex md:items-start md:gap-6 md:space-y-0">
          <SectionNav
            items={groups.map((group) => ({ id: group.id, label: t(group.titleKey) }))}
            value={active?.id ?? ''}
            onChange={setSelected}
          />

          {/* Fields stay readable on a wide screen instead of stretching the
              full 1000px+ of the content column. */}
          <div className="min-w-0 flex-1">
            {active ? (
              <div
                key={active.id}
                className="rounded-xl border border-border bg-surface px-3 py-2 md:px-5 md:py-3"
              >
                {active.nodes.map((node, index) => (
                  <div
                    key={node.path}
                    className={cn(index > 0 && 'mt-2 border-t border-border pt-2')}
                  >
                    <OptionGroup node={node} />
                  </div>
                ))}
              </div>
            ) : null}
          </div>
        </div>
      )}
    </div>
  )
}
