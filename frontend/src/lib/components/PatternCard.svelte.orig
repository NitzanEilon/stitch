<script lang="ts">
  import favoriteIcon from '../assets/pattern-card-favorite.svg';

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
      <span class="grid size-8 place-items-center rounded-full border border-[#e5e7eb] bg-white/90 shadow-sm">
        <img class="size-5" src={favoriteIcon} alt="" aria-hidden="true" />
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
