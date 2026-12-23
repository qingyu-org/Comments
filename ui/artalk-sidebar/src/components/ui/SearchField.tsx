import { Input, Spinner } from '@heroui/react'
import { Search, X } from 'lucide-react'
import { t } from '@/lib/i18n'
import { cn } from '@/lib/utils'

interface SearchFieldProps {
  value: string
  onChange: (value: string) => void
  /** Called by the clear button; defaults to `onChange('')`. */
  onClear?: () => void
  placeholder: string
  ariaLabel?: string
  /** Shows a small activity spinner beside the clear button. */
  busy?: boolean
  className?: string
}

/** The console's search box: leading icon, activity spinner and a clear button. */
export function SearchField({
  value,
  onChange,
  onClear,
  placeholder,
  ariaLabel,
  busy,
  className,
}: SearchFieldProps) {
  const clear = () => (onClear ? onClear() : onChange(''))

  return (
    <div className={cn('relative', className)}>
      <Search
        className="pointer-events-none absolute left-3 top-1/2 size-4 -translate-y-1/2 text-muted"
        aria-hidden
      />
      <Input
        value={value}
        onChange={(event) => onChange(event.target.value)}
        placeholder={placeholder}
        aria-label={ariaLabel ?? placeholder}
        fullWidth
        className={cn(
          'bg-surface pl-9',
          busy && value ? 'pr-[3.25rem]' : busy || value ? 'pr-9' : '',
        )}
      />
      {busy ? (
        <Spinner
          size="sm"
          className={cn(
            'pointer-events-none absolute top-1/2 -translate-y-1/2',
            value ? 'right-9' : 'right-2.5',
          )}
        />
      ) : null}
      {value ? (
        <button
          type="button"
          onClick={clear}
          aria-label={t('clearSearch')}
          title={t('clearSearch')}
          className="absolute right-1.5 top-1/2 grid size-7 -translate-y-1/2 place-items-center rounded-md text-muted transition-colors hover:bg-surface-secondary hover:text-foreground"
        >
          <X className="size-3.5" aria-hidden />
        </button>
      ) : null}
    </div>
  )
}
