<script module lang="ts">
  export type PatternDetailsPattern = {
    id: string;
    title: string;
    magazine: string;
    page: number;
    patternNumber: number;
    difficulty: 1 | 2 | 3 | 4;
    garmentType: string;
    target: string;
    fabric: string;
    sizeRange: 'eu32To44' | 'eu44To52';
    tags: string[];
    isFavorite: boolean;
    cover: string;
  };
</script>

<script lang="ts">
  import DifficultyLevel from './DifficultyLevel.svelte';
  import PatternCard from './PatternCard.svelte';
  import technicalDrawing from '../assets/pattern-detail-technical.jpg';
  import galleryImageOne from '../assets/pattern-detail-gallery-1.jpg';
  import galleryImageTwo from '../assets/pattern-detail-gallery-2.jpg';
  import galleryImageThree from '../assets/pattern-detail-gallery-3.jpg';

  type PatternDetailsPageProps = {
    pattern: PatternDetailsPattern;
    relatedPatterns?: PatternDetailsPattern[];
    onBack?: () => void;
    onFavoriteChange?: (isFavorite: boolean) => void;
    onEdit?: () => void;
  };

  let { pattern, relatedPatterns = [], onBack, onFavoriteChange, onEdit }: PatternDetailsPageProps = $props();

  const galleryImages = [technicalDrawing, galleryImageOne, galleryImageTwo, galleryImageThree];
  let selectedGallery = $state(0);
  let isExtracted = $state(true);
  let commentText = $state('');
  let comments = $state([
    { author: '@sewing_enthusiast', time: '2 days ago', text: 'The sizing runs a bit small on the shoulders; I recommend grading up when using a low-stretch jersey.' },
    { author: '@pattern_pro', time: '5 days ago', text: 'Beautiful drape. I added 2 inches to the hem for a midi look.' }
  ]);

  const specifications = $derived([
    { label: 'Type', value: pattern.garmentType },
    { label: 'Sizes', value: pattern.sizeRange === 'eu32To44' ? 'EU 32 – 44' : 'EU 44 – 52' },
    { label: 'Fabric', value: pattern.fabric },
    { label: 'Sheet', value: 'B (Blue Lines)' },
    { label: 'Pattern ID', value: `ST-${pattern.patternNumber}` },
    { label: 'Extracted by', value: 'Sarah Jenkins' }
  ]);

  function addComment() {
    const text = commentText.trim();
    if (!text) return;
    comments = [...comments, { author: '@you', time: 'now', text }];
    commentText = '';
  }
</script>

<main class="min-h-dvh bg-stitch-surface text-[#121e1f]">
  <div class="mx-auto w-full max-w-[1280px] px-6 py-10 md:px-8 md:py-12 lg:px-12">
    <button class="mb-7 flex min-h-11 items-center gap-2 rounded-lg px-2 font-sans text-sm font-semibold tracking-[0.04em] text-[#43474c] transition-colors hover:bg-white/60 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" onclick={() => onBack?.()}>
      <span aria-hidden="true">←</span>
      Back to Library
    </button>

    <div class="flex flex-wrap items-start justify-between gap-5">
      <h1 class="font-editorial text-4xl font-bold leading-tight text-stitch-primary md:text-[42px]">{pattern.title}</h1>
      <div class="flex items-center gap-2">
        <button class="min-h-11 rounded-lg border border-[#74777d] bg-white px-4 font-sans text-sm font-semibold text-stitch-primary transition-colors hover:bg-[#e9f6f7] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" onclick={() => navigator.share?.({ title: pattern.title })}>Share</button>
        <button class:!bg-stitch-primary={pattern.isFavorite} class:!text-white={pattern.isFavorite} class="min-h-11 rounded-lg border border-[#74777d] bg-white px-4 font-sans text-sm font-semibold text-stitch-primary transition-colors hover:bg-[#e9f6f7] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" aria-pressed={pattern.isFavorite} onclick={() => onFavoriteChange?.(!pattern.isFavorite)}>
          {pattern.isFavorite ? 'Favorited' : 'Favorite'}
        </button>
        <button class="min-h-11 rounded-lg border border-[#74777d] bg-white px-4 font-sans text-sm font-semibold text-stitch-primary transition-colors hover:bg-[#e9f6f7] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" onclick={() => onEdit?.()}>Edit</button>
      </div>
    </div>

    <section class="mt-8 grid gap-6 lg:grid-cols-[minmax(0,1.42fr)_minmax(22rem,1fr)]" aria-label="Pattern information">
      <div class="overflow-hidden rounded-xl border border-[#c4c6cd]/30 bg-white shadow-[0_1px_2px_rgba(0,0,0,0.05)]">
        <div class="relative grid min-h-[380px] place-items-center bg-[radial-gradient(circle_at_center,_#cbd5e1_0,_#cbd5e1_3%,_transparent_3.1%)] p-6 md:min-h-[500px]">
          <img class="max-h-[440px] w-full object-contain" src={galleryImages[selectedGallery]} alt={`Technical drawing for ${pattern.title}`} />
          <div class="absolute bottom-4 right-4 flex gap-2">
            <button class="grid size-10 place-items-center rounded-full bg-white/90 font-sans text-sm shadow-sm backdrop-blur focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" aria-label="Zoom image">⌕</button>
            <button class="grid size-10 place-items-center rounded-full bg-white/90 font-sans text-sm shadow-sm backdrop-blur focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" aria-label="View image full screen">⛶</button>
          </div>
        </div>
        <div class="flex gap-3 overflow-x-auto border-t border-[#c4c6cd]/30 bg-[#e3f0f1] p-4">
          {#each galleryImages as image, index}
            <button class:border-stitch-primary={selectedGallery === index} class="size-20 shrink-0 overflow-hidden rounded-lg border-2 border-transparent bg-white p-0.5 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" aria-label={`Show image ${index + 1}`} onclick={() => (selectedGallery = index)}>
              <img class="size-full object-cover" src={image} alt="" />
            </button>
          {/each}
        </div>
      </div>

      <div class="flex flex-col gap-6">
        <div class="rounded-lg bg-[#e9f6f7] p-4">
          <p class="font-sans text-sm font-medium uppercase tracking-[0.04em] text-[#4b5563]">{pattern.magazine} • p. {pattern.page}</p>
          <div class="mt-2 flex items-center justify-between gap-4">
            <span class="font-sans text-base font-medium text-[#6b7280]">#{pattern.patternNumber}</span>
            <DifficultyLevel level={pattern.difficulty} size="big" ariaLabel={`Difficulty for ${pattern.title}`} />
          </div>
        </div>

        <dl class="grid grid-cols-2 gap-4">
          {#each specifications as specification}
            <div class="min-h-[76px] rounded-lg bg-[#e9f6f7] p-4">
              <dt class="font-sans text-xs font-medium uppercase tracking-[0.05em] text-[#74777d]">{specification.label}</dt>
              <dd class="mt-1 font-sans text-sm font-semibold tracking-[0.04em] text-[#121e1f]">{specification.value}</dd>
            </div>
          {/each}
        </dl>

        <div class="flex flex-wrap gap-2" aria-label="Pattern tags">
          {#each pattern.tags as tag}
            <span class="rounded-full bg-stitch-primary px-3 py-1.5 font-sans text-xs font-semibold text-white">{tag}</span>
          {/each}
        </div>

        <section class="rounded-xl border border-[#d8e5e6] bg-white p-5" aria-labelledby="extraction-title">
          <div class="flex items-center justify-between gap-4">
            <div>
              <h2 id="extraction-title" class="font-sans text-sm font-semibold uppercase tracking-[0.05em] text-stitch-primary">Your extraction status</h2>
              <p class="mt-1 font-sans text-xs text-[#5f6368]">Keep track of the usable sizes in this pattern.</p>
            </div>
            <button class:!bg-stitch-primary={isExtracted} class="relative h-6 w-11 rounded-full bg-[#c4c6cd] transition-colors focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" role="switch" aria-checked={isExtracted} aria-label="Pattern extracted" onclick={() => (isExtracted = !isExtracted)}>
              <span class:translate-x-5={isExtracted} class="absolute left-0.5 top-0.5 size-5 rounded-full bg-white shadow transition-transform"></span>
            </button>
          </div>
          <p class="mt-5 font-sans text-xs font-medium uppercase tracking-[0.05em] text-[#74777d]">Selected extracted sizes</p>
          <div class="mt-2 flex flex-wrap gap-2">
            {#each ['34', '36', '38', '40', '42', '44'] as size}
              <span class:!bg-stitch-primary={size === "34" || size === "36" || size === "38"} class:!text-white={size === "34" || size === "36" || size === "38"} class="grid size-8 place-items-center rounded-full border border-[#c4c6cd] bg-white font-sans text-xs font-semibold text-stitch-primary">{size}</span>
            {/each}
          </div>
        </section>
      </div>
    </section>

    <section class="mt-16 border-t border-[#c4c6cd] pt-6" aria-labelledby="comments-title">
      <h2 id="comments-title" class="font-sans text-xs font-semibold uppercase tracking-[0.05em] text-[#5e5e5e]">Comments</h2>
      <div class="mt-5 space-y-5">
        {#each comments as comment}
          <article class="flex gap-3">
            <div class="grid size-8 shrink-0 place-items-center rounded-full border border-[#74777d] bg-[#e2e2e2] font-sans text-xs text-[#43474c]" aria-hidden="true">◌</div>
            <div>
              <div class="flex flex-wrap items-center gap-2">
                <strong class="font-sans text-xs tracking-[0.04em] text-black">{comment.author}</strong>
                <span class="font-sans text-[10px] text-[#5e5e5e]">{comment.time}</span>
              </div>
              <p class="mt-1 font-sans text-sm leading-5 text-black">{comment.text}</p>
            </div>
          </article>
        {/each}
      </div>
      <form class="mt-6 flex gap-3" onsubmit={(event) => { event.preventDefault(); addComment(); }}>
        <input class="min-h-11 min-w-0 flex-1 rounded-none border border-[#74777d] bg-white px-3 font-sans text-sm outline-none placeholder:text-[#a0a3a4] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" bind:value={commentText} placeholder="Add a comment…" aria-label="Add a comment" />
        <button class="min-h-11 bg-black px-5 font-sans text-xs font-bold tracking-[0.05em] text-white transition-colors hover:bg-[#2c3e50] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="submit">Post</button>
      </form>
    </section>

    {#if relatedPatterns.length}
      <section class="mt-16" aria-labelledby="related-title">
        <h2 id="related-title" class="font-editorial text-2xl font-medium text-stitch-primary">Related Magazine Patterns</h2>
        <div class="mt-6 grid justify-start gap-6" style="grid-template-columns: repeat(auto-fill, minmax(min(100%, 280px), 334px));">
          {#each relatedPatterns as related (related.id)}
            <PatternCard
              imageSrc={related.cover}
              title={related.title}
              magazine={related.magazine}
              page={related.page}
              patternNumber={related.patternNumber}
              difficulty={related.difficulty}
              status="Extracted"
              isFavorite={related.isFavorite}
            />
          {/each}
        </div>
      </section>
    {/if}
  </div>
</main>
