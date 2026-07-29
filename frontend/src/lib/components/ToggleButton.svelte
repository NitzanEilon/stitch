<script lang="ts">
  import magazinesDarkIcon from '../assets/toggle-magazines-dark.svg';
  import magazinesLightIcon from '../assets/toggle-magazines-light.svg';
  import patternsDarkIcon from '../assets/toggle-patterns-dark.svg';
  import patternsLightIcon from '../assets/toggle-patterns-light.svg';

  export type ToggleButtonValue = 'patterns' | 'magazines';

  type ToggleButtonProps = {
    /** Bind the selected library view. */
    value?: ToggleButtonValue;
    disabled?: boolean;
    onChange?: (value: ToggleButtonValue) => void;
  };

  let {
    value = $bindable<ToggleButtonValue>('patterns'),
    disabled = false,
    onChange
  }: ToggleButtonProps = $props();

  function select(nextValue: ToggleButtonValue) {
    if (disabled || nextValue === value) return;

    value = nextValue;
    onChange?.(nextValue);
  }
</script>

<div class="flex w-full max-w-[255px] rounded-xl bg-[#d8e5e6] p-1" role="group" aria-label="Library view">
  <button
    class:!bg-stitch-primary={value === 'magazines'}
    class:!text-white={value === 'magazines'}
    class="relative flex min-h-10 flex-1 items-center justify-center gap-2 rounded-lg py-2 font-sans text-base leading-6 text-[#43474c] transition-colors duration-150 enabled:hover:bg-white/40 focus-visible:z-10 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary disabled:cursor-not-allowed disabled:opacity-50"
    type="button"
    aria-pressed={value === 'magazines'}
    {disabled}
    onclick={() => select('magazines')}
  >
    <img
      class="h-[16.25px] w-[18.333px]"
      src={value === 'magazines' ? magazinesLightIcon : magazinesDarkIcon}
      alt=""
      aria-hidden="true"
    />
    <span>Magazines</span>
  </button>

  <button
    class:!bg-stitch-primary={value === 'patterns'}
    class:!text-white={value === 'patterns'}
    class:shadow-[0_1px_1px_rgba(0,0,0,0.05)]={value === 'patterns'}
    class="relative flex min-h-10 flex-1 items-center justify-center gap-2 rounded-lg py-2 font-sans text-base leading-6 text-[#43474c] transition-colors duration-150 enabled:hover:bg-white/40 focus-visible:z-10 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary disabled:cursor-not-allowed disabled:opacity-50"
    type="button"
    aria-pressed={value === 'patterns'}
    {disabled}
    onclick={() => select('patterns')}
  >
    <img
      class="h-[15px] w-[9.167px]"
      src={value === 'patterns' ? patternsLightIcon : patternsDarkIcon}
      alt=""
      aria-hidden="true"
    />
    <span>Patterns</span>
  </button>
</div>
