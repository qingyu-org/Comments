import { Button } from '@heroui/react'
import { RefreshCw, TriangleAlert } from 'lucide-react'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

interface QueryErrorProps {
  title?: string
  description?: string
  onRetry?: () => void | Promise<unknown>
  retrying?: boolean
  /** Tighter padding for errors inside an existing card or section. */
  compact?: boolean
  className?: string
}

/**
 * Shared failure state for data pages. An empty list and a failed request look
 * very different to the person using the console, so errors say what happened
 * and offer the obvious next step instead of falling through to zeros.
 */
export function QueryError({
  title,
  description,
  onRetry,
  retrying,
  compact,
  className,
}: QueryErrorProps) {
  return (
    <div
      role="alert"
      className={cn(
        'flex flex-col items-center gap-3 rounded-xl border border-danger/25 bg-danger/[0.04] text-center',
        compact ? 'px-4 py-5' : 'px-6 py-10',
        className,
      )}
    >
      <span
        className={cn(
          'grid place-items-center rounded-full bg-danger/10 text-danger',
          compact ? 'size-9' : 'size-11',
        )}
      >
        <TriangleAlert className={compact ? 'size-4' : 'size-5'} aria-hidden />
      </span>
      <div className="space-y-1">
        <p className="text-sm font-medium">{title ?? t('loadFailed')}</p>
        <p className="max-w-[52ch] text-[12.5px] leading-relaxed break-words text-muted">
          {description || t('loadFailedDesc')}
        </p>
      </div>
      {onRetry ? (
        <Button size="sm" variant="secondary" isDisabled={retrying} onPress={() => void onRetry()}>
          <RefreshCw className={cn('size-3.5', retrying && 'animate-spin')} aria-hidden />
          {t('retry')}
        </Button>
      ) : null}
    </div>
  )
}
