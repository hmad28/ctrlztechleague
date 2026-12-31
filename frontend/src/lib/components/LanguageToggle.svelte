<script lang="ts">
    import { onMount } from "svelte";
    import { i18n, initLang, setLang } from "#lib/i18n.svelte.ts";

    let { class: className = "" }: { class?: string } = $props();

    onMount(() => {
        initLang();
    });
</script>

<div
    role="group"
    aria-label="Language switcher"
    data-no-translate
    class="relative inline-grid h-[38px] shrink-0 grid-cols-2 items-center rounded-full border border-line bg-surface p-[3px] select-none {className}"
>
    <span
        aria-hidden="true"
        class="pointer-events-none absolute top-[3px] bottom-[3px] left-[3px] w-[calc(50%-3px)] rounded-full bg-brand shadow-sm transition-transform duration-200 ease-[cubic-bezier(0.22,1,0.36,1)] motion-reduce:transition-none {i18n.lang ===
        'id'
            ? 'translate-x-full'
            : 'translate-x-0'}"
    ></span>

    <button
        type="button"
        onclick={() => setLang("en")}
        aria-pressed={i18n.lang === "en"}
        class="relative z-10 flex h-full cursor-pointer items-center justify-center rounded-full px-3 text-xs leading-none font-semibold tracking-wide transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand motion-reduce:transition-none {i18n.lang ===
        'en'
            ? 'text-white'
            : 'text-muted hover:text-ink'}"
    >
        EN
    </button>

    <button
        type="button"
        onclick={() => setLang("id")}
        aria-pressed={i18n.lang === "id"}
        class="relative z-10 flex h-full cursor-pointer items-center justify-center rounded-full px-3 text-xs leading-none font-semibold tracking-wide transition-colors duration-150 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-brand motion-reduce:transition-none {i18n.lang ===
        'id'
            ? 'text-white'
            : 'text-muted hover:text-ink'}"
    >
        ID
    </button>
</div>
