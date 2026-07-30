<script lang="ts">
  import { onMount } from 'svelte';
  import LeftDrawerNavigation, { type DrawerFilters } from './lib/components/LeftDrawerNavigation.svelte';
  import PatternCard from './lib/components/PatternCard.svelte';
  import PatternDetailsPage from './lib/components/PatternDetailsPage.svelte';
  import TopAppBar from './lib/components/TopAppBar.svelte';
  import type { ToggleButtonValue } from './lib/components/ToggleButton.svelte';

  type Pattern = {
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

  const coverImage = (background: string, accent: string, label: string) =>
    'data:image/svg+xml,' +
    encodeURIComponent(
      '<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 800 584"><rect width="800" height="584" fill="' + background + '"/><path d="M0 455C170 340 315 530 500 408S690 350 800 418V584H0Z" fill="' + accent + '" opacity=".72"/><circle cx="640" cy="142" r="84" fill="#eefcfd" opacity=".25"/><path d="M225 125c-62 66-76 183-46 272m94-272c62 66 76 183 46 272M190 265h120" fill="none" stroke="#eefcfd" stroke-width="12" stroke-linecap="round" opacity=".8"/></svg>'
    );

  let patterns = $state<Pattern[]>([
    { id: 'sienna-wrap-dress', title: 'Sienna Wrap Dress', magazine: 'Atelier', page: 34, patternNumber: 113, difficulty: 2, garmentType: 'Dress', target: 'Women', fabric: 'Woven', sizeRange: 'eu32To44', tags: ['wrap', 'summer', 'linen'], isFavorite: true, cover: coverImage('#c47056', '#7e3029', 'Sienna') },
    { id: 'luna-blouse', title: 'Luna Blouse', magazine: 'Thread Journal', page: 18, patternNumber: 22, difficulty: 2, garmentType: 'Tops', target: 'Women', fabric: 'Cotton', sizeRange: 'eu32To44', tags: ['blouse', 'cotton', 'everyday'], isFavorite: false, cover: coverImage('#5f8295', '#1d3f55', 'Luna') },
    { id: 'atelier-trench', title: 'Atelier Trench', magazine: 'The Modern Maker', page: 76, patternNumber: 191, difficulty: 4, garmentType: 'Jackets & Coats', target: 'Unisex', fabric: 'Woven', sizeRange: 'eu44To52', tags: ['coat', 'tailoring', 'trench'], isFavorite: true, cover: coverImage('#9b8d79', '#4b4339', 'Atelier') },
    { id: 'weekend-trousers', title: 'Weekend Trousers', magazine: 'Sewing Notes', page: 52, patternNumber: 74, difficulty: 3, garmentType: 'Pants & Trousers', target: 'Women', fabric: 'Linen', sizeRange: 'eu44To52', tags: ['trousers', 'wide leg', 'linen'], isFavorite: false, cover: coverImage('#536c65', '#183d39', 'Weekend') },
    { id: 'meadow-skirt', title: 'Meadow Skirt', magazine: 'Atelier', page: 41, patternNumber: 128, difficulty: 1, garmentType: 'Skirts', target: 'Women', fabric: 'Woven', sizeRange: 'eu32To44', tags: ['skirt', 'beginner', 'gathered'], isFavorite: false, cover: coverImage('#b77b8d', '#71354a', 'Meadow') },
    { id: 'soft-knit-sweater', title: 'Soft Knit Sweater', magazine: 'The Modern Maker', page: 14, patternNumber: 48, difficulty: 3, garmentType: 'Sweater', target: 'Unisex', fabric: 'Knit', sizeRange: 'eu44To52', tags: ['sweater', 'knit', 'layering'], isFavorite: true, cover: coverImage('#9b8bb1', '#51416e', 'Soft Knit') },
    { id: 'seaside-swimsuit', title: 'Seaside Swimsuit', magazine: 'Thread Journal', page: 67, patternNumber: 86, difficulty: 3, garmentType: 'Swimwear', target: 'Women', fabric: 'Stretch', sizeRange: 'eu32To44', tags: ['swim', 'stretch', 'holiday'], isFavorite: false, cover: coverImage('#3e94a2', '#155667', 'Seaside') },
    { id: 'market-tote', title: 'Market Tote', magazine: 'Sewing Notes', page: 9, patternNumber: 17, difficulty: 1, garmentType: 'Bag', target: 'Unisex', fabric: 'Denim', sizeRange: 'eu32To44', tags: ['bag', 'tote', 'quick make'], isFavorite: false, cover: coverImage('#ba8d54', '#6d4823', 'Market') }
  ]);

  let query = $state('');
  let view = $state<ToggleButtonValue>('patterns');
  let filters = $state<DrawerFilters>({
    garmentType: [],
    target: [],
    recommendedFabric: [],
    status: [],
    sizeRange: { eu32To44: false, eu44To52: false },
    difficulty: 1
  });
  let lastDifficulty = $state<DrawerFilters['difficulty']>(1);
  let hasDifficultyFilter = $state(false);
  let isLoading = $state(true);
  let notice = $state('');
  let currentPatternId = $state<string | null>(null);
  const selectedPattern = $derived(currentPatternId ? patterns.find((pattern) => pattern.id === currentPatternId) : undefined);
  let isSignedIn = $state(false);

  const visiblePatterns = $derived(
    patterns.filter((pattern) => {
      const searchable = (pattern.title + ' ' + pattern.patternNumber + ' ' + pattern.tags.join(' ')).toLowerCase();
      const matchesSearch = searchable.includes(query.trim().toLowerCase());
      const matches = (selected: string[], value: string) => selected.length === 0 || selected.includes(value);
      const matchesStatus =
        filters.status.length === 0 ||
        filters.status.includes('Extracted') ||
        (filters.status.includes('Favorites') && pattern.isFavorite);
      const matchesSize =
        (!filters.sizeRange.eu32To44 && !filters.sizeRange.eu44To52) || filters.sizeRange[pattern.sizeRange];

      return (
        matchesSearch &&
        matches(filters.garmentType, pattern.garmentType) &&
        matches(filters.target, pattern.target) &&
        matches(filters.recommendedFabric, pattern.fabric) &&
        matchesStatus &&
        matchesSize &&
        (!hasDifficultyFilter || pattern.difficulty === filters.difficulty)
      );
    })
  );

  onMount(() => {
    const timer = window.setTimeout(() => (isLoading = false), 650);
    const readRoute = () => {
      const id = window.location.hash.replace('#/patterns/', '');
      currentPatternId = id && id !== 'new' ? id : null;
    };
    readRoute();
    window.addEventListener('popstate', readRoute);
    return () => {
      window.clearTimeout(timer);
      window.removeEventListener('popstate', readRoute);
    };
  });

  function syncFilters(next: DrawerFilters) {
    if (next.difficulty !== lastDifficulty) hasDifficultyFilter = true;
    lastDifficulty = next.difficulty;
    filters = next;
  }

  function resetFilters() {
    hasDifficultyFilter = false;
    lastDifficulty = filters.difficulty;
    notice = 'Filters reset.';
  }

  function openPattern(id: string) {
    currentPatternId = id;
    window.history.pushState({}, '', '#/patterns/' + id);
  }

  function backToLibrary() {
    currentPatternId = null;
    window.history.pushState({}, '', '#/');
    notice = '';
  }

  function startPatternCreation() {
    window.history.pushState({}, '', '#/patterns/new');
    notice = 'Pattern creation started.';
  }

  function toggleFavorite(id: string, isFavorite: boolean) {
    patterns = patterns.map((pattern) => (pattern.id === id ? { ...pattern, isFavorite } : pattern));
  }
</script>

<svelte:head>
  <title>Library · Stitch</title>
  <meta name="description" content="Browse and filter your personal sewing pattern library." />
</svelte:head>

{#if selectedPattern}
  <PatternDetailsPage
    pattern={selectedPattern}
    relatedPatterns={patterns.filter((pattern) => pattern.id !== selectedPattern.id).slice(0, 4)}
    onBack={backToLibrary}
    onFavoriteChange={(isFavorite) => toggleFavorite(selectedPattern.id, isFavorite)}
    onEdit={() => (notice = 'Pattern editing started.')}
  />
{:else}
<main class="flex h-dvh min-w-0 overflow-hidden bg-[#fffaf7] text-[#121e1f]">
  <LeftDrawerNavigation bind:view bind:filters onFiltersChange={syncFilters} onResetFilters={resetFilters} onSettings={() => (notice = 'Settings opened.')} />

  <section class="flex min-w-0 flex-1 flex-col overflow-hidden" aria-label="Sewing pattern library">
    <div class="shrink-0 border-b border-[#e3f0f1] bg-white">
      <TopAppBar
        bind:query
        bind:isSignedIn
        actionLabel="Add Pattern"
        onAction={startPatternCreation}
        onSignIn={() => (notice = 'You are signed in.')}
        onSignOut={() => (notice = 'You are signed out.')}
        onNotifications={() => (notice = 'You have no new notifications.')}
        onSettings={() => (notice = 'Settings opened.')}
      />
    </div>

    <div class="min-h-0 flex-1 overflow-y-auto overscroll-contain">
      <div class="mx-auto w-full max-w-[1280px] px-6 py-8 md:px-8 lg:px-12">
        {#if notice}
          <div class="mb-6 flex min-h-11 items-center justify-between rounded-lg border border-[#d8e5e6] bg-[#eefcfd] px-4 font-sans text-sm text-stitch-primary" role="status">
            <span>{notice}</span>
            <button class="min-h-11 px-2 font-semibold underline underline-offset-4" type="button" onclick={() => (notice = '')}>Dismiss</button>
          </div>
        {/if}

        {#if view === 'magazines'}
          <div class="grid min-h-[420px] place-items-center rounded-3xl border border-dashed border-[#c4c6cd] bg-white px-6 text-center">
            <div>
              <div class="mx-auto grid size-20 place-items-center rounded-full bg-[#e9f6f7] font-editorial text-4xl text-stitch-primary" aria-hidden="true">✦</div>
              <h2 class="mt-6 font-editorial text-3xl font-bold text-stitch-primary">Your magazine shelf is empty</h2>
              <p class="mx-auto mt-3 max-w-md font-sans text-base leading-6 text-[#43474c]">Add a magazine to start collecting the issues behind your favourite patterns.</p>
            </div>
          </div>
        {:else if isLoading}
          <div class="grid justify-start gap-6" style="grid-template-columns: repeat(auto-fill, minmax(min(100%, 280px), 334px));" aria-label="Loading patterns" aria-busy="true">
            {#each Array(8) as _}
              <div class="h-[368px] w-full max-w-[334px] animate-pulse overflow-hidden rounded-3xl border border-[#e5e7eb] bg-white">
                <div class="h-[244px] bg-[#d8e5e6]"></div>
                <div class="space-y-4 p-5">
                  <div class="h-7 w-3/4 rounded bg-[#e3f0f1]"></div>
                  <div class="h-4 w-1/2 rounded bg-[#e3f0f1]"></div>
                  <div class="mt-7 flex justify-between"><div class="h-4 w-10 rounded bg-[#e3f0f1]"></div><div class="h-3 w-11 rounded-full bg-[#e3f0f1]"></div></div>
                </div>
              </div>
            {/each}
          </div>
        {:else if visiblePatterns.length}
          <p class="mb-6 font-sans text-sm leading-5 text-[#43474c]" aria-live="polite">
            {visiblePatterns.length} {visiblePatterns.length === 1 ? 'pattern' : 'patterns'} in your library
          </p>
          <div class="grid justify-start gap-6" style="grid-template-columns: repeat(auto-fill, minmax(min(100%, 280px), 334px));">
            {#each visiblePatterns as pattern (pattern.id)}
              <PatternCard
                imageSrc={pattern.cover}
                title={pattern.title}
                magazine={pattern.magazine}
                page={pattern.page}
                patternNumber={pattern.patternNumber}
                difficulty={pattern.difficulty}
                status="Extracted"
                isFavorite={pattern.isFavorite}
                onOpen={() => openPattern(pattern.id)}
                onFavoriteChange={(isFavorite) => toggleFavorite(pattern.id, isFavorite)}
              />
            {/each}
          </div>
        {:else}
          <div class="grid min-h-[420px] place-items-center rounded-3xl border border-dashed border-[#c4c6cd] bg-white px-6 text-center">
            <div>
              <div class="mx-auto grid size-20 place-items-center rounded-full bg-[#e9f6f7] font-editorial text-4xl text-stitch-primary" aria-hidden="true">✂</div>
              <h2 class="mt-6 font-editorial text-3xl font-bold text-stitch-primary">Your library is empty</h2>
              <p class="mx-auto mt-3 max-w-md font-sans text-base leading-6 text-[#43474c]">No patterns match these filters. Clear a filter or add your first sewing pattern to begin building your collection.</p>
              <button class="mt-6 min-h-11 rounded-lg bg-stitch-tertiary px-5 font-sans text-sm font-semibold text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.18)] transition-colors hover:bg-[#7f0017] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" onclick={startPatternCreation}>Add Pattern</button>
            </div>
          </div>
        {/if}
      </div>
    </div>
  </section>
</main>
{/if}
