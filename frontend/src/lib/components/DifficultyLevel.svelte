<script module lang="ts">
  export type DifficultyLevelValue = 1 | 2 | 3 | 4;
  export type DifficultyLevelSize = 'default' | 'big';

  export const difficultyDetails: Record<
    DifficultyLevelValue,
    { name: string; description: string }
  > = {
    1: {
      name: 'Very Easy',
      description: 'Quick and simple construction with minimal pieces, ideal for absolute beginners.'
    },
    2: {
      name: 'Easy',
      description: 'Straightforward designs with basic elements such as simple waistbands or hems.'
    },
    3: {
      name: 'Intermediate',
      description: 'Moderate complexity requiring prior sewing experience, such as invisible zippers, collars, or simple linings.'
    },
    4: {
      name: 'Challenging',
      description: 'Advanced, highly detailed projects involving tailored construction, complex pleating, or intricate finishes.'
    }
  };
</script>

<script lang="ts">
  type DifficultyLevelProps = {
    /** A sewing difficulty from 1 (Very Easy) to 4 (Challenging). */
    level?: number;
    size?: DifficultyLevelSize;
    /** Makes each dot a selectable difficulty option instead of a display-only rating. */
    selectable?: boolean;
    disabled?: boolean;
    ariaLabel?: string;
    onChange?: (level: DifficultyLevelValue) => void;
  };

  let {
    level = $bindable(1),
    size = 'default',
    selectable = false,
    disabled = false,
    ariaLabel = 'Pattern difficulty',
    onChange
  }: DifficultyLevelProps = $props();

  const currentLevel = $derived(Math.max(1, Math.min(4, Math.round(level))) as DifficultyLevelValue);
  const detail = $derived(difficultyDetails[currentLevel]);
  const dotSizeClass = $derived(size === 'big' ? 'size-4' : 'size-2');

  function select(nextLevel: DifficultyLevelValue) {
    if (disabled || nextLevel === currentLevel) return;

    level = nextLevel;
    onChange?.(nextLevel);
  }
</script>

{#if selectable}
  <div class="flex items-center justify-center gap-1" role="radiogroup" aria-label={ariaLabel}>
    {#each [1, 2, 3, 4] as dot}
      {@const dotLevel = dot as DifficultyLevelValue}
      <button
        class:!bg-stitch-primary={dotLevel <= currentLevel}
        class:!bg-[#c4c6cd]={dotLevel > currentLevel}
        class={[
          'rounded-xl transition-transform duration-150 hover:scale-110 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary disabled:cursor-not-allowed disabled:opacity-50',
          dotSizeClass
        ].join(' ')}
        type="button"
        role="radio"
        aria-checked={dotLevel === currentLevel}
        aria-label={`${dotLevel} dot${dotLevel === 1 ? '' : 's'}: ${difficultyDetails[dotLevel].name}. ${difficultyDetails[dotLevel].description}`}
        {disabled}
        onclick={() => select(dotLevel)}
      ></button>
    {/each}
  </div>
{:else}
  <div
    class="flex items-center justify-center gap-1"
    role="img"
    aria-label={`${ariaLabel}: ${currentLevel} out of 4 — ${detail.name}. ${detail.description}`}
  >
    {#each [1, 2, 3, 4] as dot}
      <span
        class:!bg-stitch-primary={dot <= currentLevel}
        class:!bg-[#c4c6cd]={dot > currentLevel}
        class={`rounded-xl ${dotSizeClass}`}
        aria-hidden="true"
      ></span>
    {/each}
  </div>
{/if}
