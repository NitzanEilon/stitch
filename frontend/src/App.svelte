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

  type PatternResponse = Omit<Pattern, 'cover'> & { cover: { background: string; accent: string } };

  let patterns = $state<Pattern[]>([]);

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
    void fetch(import.meta.env.BASE_URL + 'patterns.json')
      .then(async (response) => {
        if (!response.ok) throw new Error(`Request failed with ${response.status}`);
        const payload = (await response.json()) as { patterns: PatternResponse[] };
        patterns = payload.patterns.map(({ cover, ...pattern }) => ({
          ...pattern,
          cover: coverImage(cover.background, cover.accent, pattern.title)
        }));
      })
      .catch(() => {
        notice = 'Unable to load patterns. Please try again later.';
      });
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
