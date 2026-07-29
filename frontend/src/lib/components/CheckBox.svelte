<script lang="ts">
  import checkIcon from '../assets/checkbox-check.svg';

  type CheckBoxProps = {
    /** Bind this to the checked filter state. */
    checked?: boolean;
    ariaLabel?: string;
    name?: string;
    value?: string;
    disabled?: boolean;
    onChange?: (checked: boolean) => void;
  };

  let {
    checked = $bindable(false),
    ariaLabel = 'Checkbox',
    name,
    value,
    disabled = false,
    onChange
  }: CheckBoxProps = $props();
</script>

<label class="relative block size-4" aria-label={ariaLabel}>
  <input
    class="peer absolute inset-0 size-4 cursor-pointer opacity-0 disabled:cursor-not-allowed"
    type="checkbox"
    bind:checked
    {name}
    {value}
    {disabled}
    onchange={() => onChange?.(checked)}
  />
  <span
    class:!border-stitch-primary={checked}
    class:!bg-stitch-primary={checked}
    class="grid size-4 place-items-center rounded border border-[#74777d] bg-white peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-stitch-primary peer-disabled:opacity-50"
    aria-hidden="true"
  >
    {#if checked}
      <img class="h-[7px] w-[8.987px]" src={checkIcon} alt="" />
    {/if}
  </span>
</label>
