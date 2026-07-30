<script lang="ts">
  type PatternCardProps = {
    /** URL for the sewing-pattern cover image displayed in the card header. */
    imageSrc: string;
    /** Decorative by default because the pattern title already labels the card. */
    imageAlt?: string;
    title: string;
    magazine: string;
    page: string | number;
    patternNumber: string | number;
    /** A value from 0 (beginner) to 4 (advanced). */
    difficulty?: number;
    status?: string;
    isFavorite?: boolean;
    /** Destination for opening the pattern detail view. */
    href?: string;
    /** Use this when navigation is handled by the application instead of an href. */
    onOpen?: () => void;
    onFavoriteChange?: (isFavorite: boolean) => void;
  };

  let {
    imageSrc,
    imageAlt = '',
    title,
    magazine,
    page,
    patternNumber,
    difficulty = 0,
    status = 'Extracted',
    isFavorite = false,
    href,
    onOpen,
    onFavoriteChange
  }: PatternCardProps = $props();

  const difficultyLevel = $derived(Math.max(0, Math.min(4, Math.round(difficulty))));

  function toggleFavorite() {
    onFavoriteChange?.(!isFavorite);
  }
</script>

<article
  class="group relative isolate h-[368px] w-full max-w-[334px] overflow-hidden rounded-3xl border border-[#e5e7eb] bg-white shadow-[0_1px_2px_rgba(0,0,0,0.05)] transition-shadow duration-200 hover:shadow-[0_8px_24px_rgba(44,62,80,0.12)]"
>
  {#if href}
    <a
      class="absolute inset-0 z-10 rounded-3xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#162839]"
      href={href}
      aria-label={`Open ${title}`}
    ></a>
  {:else if onOpen}
    <button
      class="absolute inset-0 z-10 rounded-3xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#162839]"
      type="button"
      aria-label={`Open ${title}`}
      onclick={onOpen}
    ></button>
  {/if}

  <div class="relative h-[244px] overflow-hidden">
    <img class="absolute inset-0 size-full object-cover" src={imageSrc} alt={imageAlt} />
    <span
      class="absolute left-4 top-4 rounded-full bg-[#d1f1d1] px-3 py-1 font-sans text-xs font-semibold leading-4 text-[#2d5a27]"
    >
      {status}
    </span>

    <button
      class="absolute right-2 top-2 z-20 grid size-11 place-items-center rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-[#162839]"
      type="button"
      aria-label={isFavorite ? `Remove ${title} from favorites` : `Add ${title} to favorites`}
      aria-pressed={isFavorite}
      onclick={toggleFavorite}
    >
      <span
        class:!border-[#940039]={isFavorite}
        class:!bg-[#940039]={isFavorite}
        class="grid size-8 place-items-center rounded-full border border-[#e5e7eb] bg-white/90 shadow-sm transition-colors"
      >
        <svg class:fill-white={isFavorite} class:stroke-white={isFavorite} class="size-5 fill-transparent stroke-[#9ca3af]" viewBox="0 0 20 20" aria-hidden="true">
          <path
            d="M9.56667 2.91583C9.63875 2.73999 9.80996 2.62515 10 2.62515C10.19 2.62515 10.3612 2.73999 10.4333 2.91583L12.2042 7.175C12.2717 7.33749 12.4246 7.44849 12.6 7.4625L17.1983 7.83083C17.6142 7.86417 17.7825 8.38333 17.4658 8.65417L13.9625 11.6558C13.8291 11.77 13.7705 11.9491 13.8108 12.12L14.8817 16.6075C14.9257 16.7916 14.8545 16.9841 14.7014 17.0953C14.5482 17.2066 14.3431 17.2147 14.1817 17.1158L10.2442 14.7117C10.0942 14.6203 9.90578 14.6203 9.75583 14.7117L5.81833 17.1167C5.65688 17.2155 5.45181 17.2074 5.29864 17.0962C5.14547 16.9849 5.07432 16.7924 5.11833 16.6083L6.18917 12.12C6.22966 11.9491 6.1711 11.7699 6.0375 11.6558L2.53417 8.65417C2.38989 8.53118 2.33399 8.33334 2.39257 8.15304C2.45115 7.97274 2.61266 7.84554 2.80167 7.83083L7.4 7.4625C7.57542 7.44849 7.72825 7.33749 7.79583 7.175L9.56667 2.91667V2.91583"
            stroke-width="1.25"
            stroke-linecap="round"
            stroke-linejoin="round"
          />
        </svg>
      </span>
    </button>
  </div>

  <div class="flex h-[122px] flex-col justify-between px-5 py-4">
    <div class="flex flex-col gap-2">
      <h2
        class="overflow-hidden font-editorial text-2xl font-bold leading-[30px] text-[#2c3e50] [-webkit-box-orient:vertical] [-webkit-line-clamp:2] [display:-webkit-box]"
      >
        {title}
      </h2>
      <p class="font-sans text-base font-medium uppercase leading-4 tracking-[0.6px] text-[#4b5563]">
        {magazine} • p. {page}
      </p>
    </div>

    <footer class="flex items-center justify-between">
      <span class="font-sans text-base font-medium leading-6 text-[#6b7280]">#{patternNumber}</span>
      <span class="flex gap-1" aria-label={`Difficulty: ${difficultyLevel} out of 4`}>
        {#each Array(4) as _, index}
          <span
            class:!bg-[#940039]={index < difficultyLevel}
            class:bg-[#e0bec2]={index >= difficultyLevel}
            class="size-2 rounded-full"
            aria-hidden="true"
          ></span>
        {/each}
      </span>
    </footer>
  </div>
</article>
