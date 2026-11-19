export const DEFAULT_LOCALE = "en";
export const SUPPORTED_LOCALES = [DEFAULT_LOCALE, "zh-CN"] as const;
export type AppLocale = (typeof SUPPORTED_LOCALES)[number];
export const LOCALE_STORAGE_KEY = "torquex_locale";
export const LEGACY_LOCALE_STORAGE_KEY = "artex_locale";

export function resolveLocale(value: string | null | undefined): AppLocale {
  if (/^en(?:-|$)/i.test(value ?? "")) return "en";
  if (/^zh(?:-|$)/i.test(value ?? "")) return "zh-CN";
  return DEFAULT_LOCALE;
}
