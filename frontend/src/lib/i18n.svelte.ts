const browser = typeof window !== 'undefined';

export type Locale = 'en' | 'id';

const STORAGE_KEY = 'takarin_lang';

let current = $state<Locale>('id');
let initialized = false;

export const i18n = {
    get lang(): Locale {
        return current;
    },
    set lang(next: Locale) {
        setLang(next);
    }
};

export function initLang(): void {
    if (!browser || initialized) return;
    initialized = true;

    const saved = localStorage.getItem(STORAGE_KEY);
    if (saved === 'en' || saved === 'id') {
        current = saved;
    }
    document.documentElement.lang = current;
}

export function setLang(next: Locale): void {
    current = next;
    if (browser) {
        localStorage.setItem(STORAGE_KEY, next);
        document.documentElement.lang = next;
    }
}

export function toggleLang(): void {
    setLang(current === 'en' ? 'id' : 'en');
}

/**
 * Helper native Svelte 5: tr(teksInggris, teksIndonesia)
 */
export function tr(en: string, id: string): string {
    return current === 'en' ? en : id;
}