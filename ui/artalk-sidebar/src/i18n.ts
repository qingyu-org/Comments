import { en } from './i18n-en'

/** The shape every locale file must implement; English is the source of truth. */
export type MessageSchema = typeof en

/**
 * A locale may translate only part of the console. Missing keys fall back to
 * English at lookup time, so a new feature does not require touching every
 * locale file before it can ship.
 */
export type LocaleMessages = Partial<MessageSchema>
