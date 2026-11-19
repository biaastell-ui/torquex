"use client";

export function setLocalStorageValue(key: string, value: string) {
  try {
    window.localStorage.setItem(key, value);
  } catch (error) {
    if (process.env.NODE_ENV !== "production") {
      console.error("[localStorage] Failed to write value:", error);
    }
  }
}

function legacyKeyFor(key: string): string | null {
  if (key.startsWith("torquex.")) return `artex.${key.slice("torquex.".length)}`;
  if (key.startsWith("torquex_")) return `artex_${key.slice("torquex_".length)}`;
  return null;
}

export function getLocalStorageValue(key: string): string | null {
  try {
    const current = window.localStorage.getItem(key);
    if (current !== null) return current;
    const legacy = legacyKeyFor(key);
    if (!legacy) return null;
    const old = window.localStorage.getItem(legacy);
    if (old !== null) {
      window.localStorage.setItem(key, old);
      window.localStorage.removeItem(legacy);
    }
    return old;
  } catch {
    return null;
  }
}
