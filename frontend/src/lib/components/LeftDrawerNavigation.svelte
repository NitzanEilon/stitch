<script lang="ts">
  import settingsIcon from '../assets/drawer-settings.svg';
  import CheckBox from './CheckBox.svelte';
  import Chip, { filterChipOptions } from './Chip.svelte';
  import DifficultyLevel, { type DifficultyLevelValue } from './DifficultyLevel.svelte';
  import ToggleButton, { type ToggleButtonValue } from './ToggleButton.svelte';

  export type DrawerFilters = {
    garmentType: string[];
    target: string[];
    recommendedFabric: string[];
    status: string[];
    sizeRange: {
      eu32To44: boolean;
      eu44To52: boolean;
    };
    difficulty: DifficultyLevelValue;
  };

  type ChipFilterName = 'garmentType' | 'target' | 'recommendedFabric' | 'status';

  type LeftDrawerNavigationProps = {
    /** Bind the library content currently shown in the main view. */
    view?: ToggleButtonValue;
    /** Bind the active filters to apply them to the visible library content. */
    filters?: DrawerFilters;
    onViewChange?: (view: ToggleButtonValue) => void;
    onFiltersChange?: (filters: DrawerFilters) => void;
    onResetFilters?: () => void;
    onSettings?: () => void;
  };

  let {
    view = $bindable<ToggleButtonValue>('patterns'),
    filters = $bindable<DrawerFilters>({
      garmentType: [],
      target: [],
      recommendedFabric: [],
      status: [],
      sizeRange: { eu32To44: false, eu44To52: false },
      difficulty: 1
    }),
    onViewChange,
    onFiltersChange,
    onResetFilters,
    onSettings
  }: LeftDrawerNavigationProps = $props();

  const filterGroups: Array<{
    title: string;
    optionKey: keyof typeof filterChipOptions;
    filterKey: ChipFilterName;
  }> = [
    { title: 'GARMENT TYPE', optionKey: 'Garment Type', filterKey: 'garmentType' },
    { title: 'TARGET', optionKey: 'Target', filterKey: 'target' },
    {
      title: 'RECOMMENDED FABRIC',
      optionKey: 'Recommended Fabric Type',
      filterKey: 'recommendedFabric'
    },
    { title: 'STATUS', optionKey: 'Status', filterKey: 'status' }
  ];

  function updateFilters(next: DrawerFilters) {
    filters = next;
    onFiltersChange?.(next);
  }

  function setChip(filterKey: ChipFilterName, label: string, selected: boolean) {
    const current = filters[filterKey];
    const values = selected
      ? [...new Set([...current, label])]
      : current.filter((value) => value !== label);

    updateFilters({ ...filters, [filterKey]: values } as DrawerFilters);
  }

  function setSizeRange(range: keyof DrawerFilters['sizeRange'], checked: boolean) {
    updateFilters({ ...filters, sizeRange: { ...filters.sizeRange, [range]: checked } });
  }

  function setDifficulty(difficulty: DifficultyLevelValue) {
    updateFilters({ ...filters, difficulty });
  }

  function resetFilters() {
    updateFilters({
      garmentType: [],
      target: [],
      recommendedFabric: [],
      status: [],
      sizeRange: { eu32To44: false, eu44To52: false },
      difficulty: 1
    });
    onResetFilters?.();
  }
</script>

<aside
  class="sticky top-0 hidden h-dvh w-72 shrink-0 flex-col overflow-hidden border-r border-[#c4c6cd] bg-[#e9f6f7] p-4 md:flex"
  aria-label="Pattern library filters"
>
  <ToggleButton bind:value={view} onChange={onViewChange} />

  <div class="mt-8 min-h-0 flex-1 overflow-y-auto px-2 pb-8" aria-label="Filter patterns">
    <div class="flex flex-col gap-8">
      {#each filterGroups as group}
        <section class="flex flex-col gap-4" aria-labelledby={`${group.filterKey}-heading`}>
          <h2
            class="px-2 font-sans text-base font-normal uppercase leading-6 tracking-[0.05em] text-stitch-primary"
            id={`${group.filterKey}-heading`}
          >
            {group.title}
          </h2>
          <div class="flex flex-wrap gap-2 px-2">
            {#each filterChipOptions[group.optionKey] as label}
              <Chip
                label={label}
                selected={filters[group.filterKey].includes(label)}
                onChange={(selected) => setChip(group.filterKey, label, selected)}
              />
            {/each}
          </div>
        </section>
      {/each}

      <section class="flex flex-col gap-4" aria-labelledby="size-range-heading">
        <h2
          class="px-2 font-sans text-base font-normal uppercase leading-6 tracking-[0.05em] text-stitch-primary"
          id="size-range-heading"
        >
          SIZE RANGE
        </h2>
        <div class="flex flex-col gap-2 px-2">
          <label class="flex min-h-6 cursor-pointer items-center gap-3 font-sans text-base leading-6 text-[#121e1f]">
            <CheckBox
              checked={filters.sizeRange.eu32To44}
              ariaLabel="EU 32 to 44"
              onChange={(checked) => setSizeRange('eu32To44', checked)}
            />
            <span>EU 32 - 44</span>
          </label>
          <label class="flex min-h-6 cursor-pointer items-center gap-3 font-sans text-base leading-6 text-[#121e1f]">
            <CheckBox
              checked={filters.sizeRange.eu44To52}
              ariaLabel="EU 44 to 52"
              onChange={(checked) => setSizeRange('eu44To52', checked)}
            />
            <span>EU 44 - 52</span>
          </label>
        </div>
      </section>

      <section class="flex flex-col gap-4" aria-labelledby="difficulty-heading">
        <h2
          class="px-2 font-sans text-base font-normal uppercase leading-6 tracking-[0.05em] text-stitch-primary"
          id="difficulty-heading"
        >
          DIFFICULTY
        </h2>
        <DifficultyLevel
          level={filters.difficulty}
          size="big"
          selectable
          ariaLabel="Filter by difficulty"
          onChange={setDifficulty}
        />
      </section>

      <button
        class="min-h-11 self-start rounded-lg px-3 font-sans text-sm font-semibold text-stitch-primary underline decoration-[#74777d] underline-offset-4 transition-colors hover:bg-white/50 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary"
        type="button"
        onclick={resetFilters}
      >
        Reset filters
      </button>
    </div>
  </div>

  <div class="border-t border-[#c4c6cd] pt-4">
    <button
      class="flex min-h-10 w-full items-center gap-4 px-4 py-2 font-sans text-base leading-6 text-[#43474c] transition-colors hover:bg-white/40 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary"
      type="button"
      onclick={onSettings}
    >
      <img class="size-5 shrink-0" src={settingsIcon} alt="" aria-hidden="true" />
      <span>Settings</span>
    </button>
  </div>
</aside>
