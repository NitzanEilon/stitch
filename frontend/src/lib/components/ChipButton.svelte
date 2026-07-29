<script lang="ts">
  type ChipButtonProps = {
    label?: string;
    /** Bind this for filter chips that can be marked or cleared. */
    selected?: boolean;
    disabled?: boolean;
    onChange?: (selected: boolean) => void;
  };

  let { label = 'All', selected = $bindable(true), disabled = false, onChange }: ChipButtonProps = $props();

  function toggle() {
    if (disabled) return;

    selected = !selected;
    onChange?.(selected);
  }
</script>

<button
  class:!border-stitch-primary={selected}
  class:!bg-stitch-primary={selected}
  class:!text-white={selected}
  class="relative rounded-full border border-[#74777d] bg-transparent px-[13px] py-[7px] font-sans text-xs font-medium leading-4 text-[#43474c] transition-colors duration-150 enabled:hover:border-stitch-primary enabled:hover:bg-stitch-primary/10 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary disabled:cursor-not-allowed disabled:opacity-50"
  type="button"
  aria-pressed={selected}
  {disabled}
  onclick={toggle}
>
  {label}
</button>
