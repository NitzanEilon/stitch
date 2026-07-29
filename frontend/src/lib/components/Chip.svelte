<script module lang="ts">
  /** The filter groups available in the pattern-library drawer. */
  export const filterChipOptions = {
    'Garment Type': [
      'Dress',
      'Pants & Trousers',
      'Tops',
      'Skirts',
      'Jackets & Coats',
      'Sweater',
      'Jumpsuit',
      'Underwear',
      'Swimwear',
      'Accessories',
      'Bag',
      'Hat',
      'Misc.'
    ],
    Target: ['Women', 'Men', 'Kids', 'Baby', 'Pets', 'Misc.', 'Unisex'],
    'Recommended Fabric Type': [
      'Woven',
      'Knit',
      'Stretch',
      'Denim',
      'Linen',
      'Cotton',
      'Jersey',
      'Silk',
      'Wool',
      'Leather'
    ],
    Status: ['Favorites', 'Extracted']
  } as const;

  export type FilterChipCategory = keyof typeof filterChipOptions;
  export type FilterChipLabel = (typeof filterChipOptions)[FilterChipCategory][number];
</script>

<script lang="ts">
  import ChipButton from './ChipButton.svelte';

  type ChipProps = {
    label: string;
    /** Bind this value when the chip is used to include or remove a filter. */
    selected?: boolean;
    disabled?: boolean;
    onChange?: (selected: boolean) => void;
  };

  let { label, selected = $bindable(false), disabled = false, onChange }: ChipProps = $props();
</script>

<ChipButton {label} bind:selected {disabled} {onChange} />
