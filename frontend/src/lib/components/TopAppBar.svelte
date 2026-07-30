<script lang="ts">
  type TopAppBarProps = {
    /** The title shown for the current top-level view. */
    title?: string;
    /** Bind this value to filter the current view as the user types. */
    query?: string;
    placeholder?: string;
    onSearch?: (query: string) => void;
    /** Optional primary action shown at the end of the app bar. */
    actionLabel?: string;
    onAction?: () => void;
    /** Whether the current user has an active session. */
    isSignedIn?: boolean;
    onSignIn?: () => void;
    onSignOut?: () => void;
    onSettings?: () => void;
    onNotifications?: () => void;
  };

  import searchIcon from '../assets/top-app-bar-search.svg';

  let {
    title = 'Library',
    query = $bindable(''),
    placeholder = 'Search by name, number, or tag',
    onSearch,
    actionLabel,
    onAction,
    isSignedIn = $bindable(false),
    onSignIn,
    onSignOut,
    onSettings,
    onNotifications
  }: TopAppBarProps = $props();

  let isProfileMenuOpen = $state(false);

  function toggleProfileMenu() {
    isProfileMenuOpen = !isProfileMenuOpen;
  }

  function toggleSession() {
    isSignedIn = !isSignedIn;
    isProfileMenuOpen = false;
    if (isSignedIn) onSignIn?.();
    else onSignOut?.();
  }
</script>

<header class="flex h-[104px] w-full items-start gap-5 overflow-visible bg-white px-7 py-6">
  <h1 class="w-[clamp(9rem,24vw,258px)] shrink-0 font-editorial text-[32px] font-bold leading-10 text-stitch-primary">
    {title}
  </h1>

  <div class="flex h-12 min-w-0 flex-1 items-center gap-3 rounded-lg bg-stitch-surface px-4" role="search">
    <img class="size-5 shrink-0" src={searchIcon} alt="" aria-hidden="true" />
    <input
      class="h-full min-w-0 flex-1 bg-transparent font-sans text-base text-[#43474c] outline-none placeholder:text-[#43474c] focus-visible:placeholder:text-[#6b7280]"
      type="search"
      bind:value={query}
      {placeholder}
      aria-label="Search patterns"
      oninput={() => onSearch?.(query)}
    />
  </div>

  {#if actionLabel && onAction}
    <button
      class="h-12 shrink-0 rounded-lg bg-stitch-tertiary px-5 font-sans text-sm font-semibold tracking-[0.02em] text-white shadow-[inset_0_1px_0_rgba(255,255,255,0.18)] transition-colors hover:bg-[#7f0017] focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary"
      type="button"
      onclick={onAction}
    >
      {actionLabel}
    </button>
  {/if}
  <div class="relative shrink-0">
    <button
      class:!bg-stitch-surface={isProfileMenuOpen}
      class="grid size-12 place-items-center rounded-full border border-[#d8e5e6] bg-white text-stitch-primary transition-colors hover:bg-stitch-surface focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary"
      type="button"
      aria-label="Open profile menu"
      aria-haspopup="menu"
      aria-expanded={isProfileMenuOpen}
      onclick={toggleProfileMenu}
    >
      <svg class="size-6" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" aria-hidden="true">
        <circle cx="12" cy="8" r="3.5"></circle>
        <path d="M4.75 20.25c.8-3.3 3.53-5.5 7.25-5.5s6.45 2.2 7.25 5.5"></path>
      </svg>
    </button>

    {#if isProfileMenuOpen}
      <div class="absolute right-0 top-[calc(100%+0.5rem)] z-30 w-56 overflow-hidden rounded-xl border border-[#d8e5e6] bg-white p-2 shadow-[0_14px_30px_rgba(22,40,57,0.16)]" role="menu" aria-label="Profile menu">
        <p class="px-3 py-2 font-sans text-xs font-semibold uppercase tracking-[0.08em] text-[#5f6368]">
          {isSignedIn ? 'Signed in' : 'Account'}
        </p>
        <button class="flex min-h-11 w-full items-center rounded-lg px-3 text-left font-sans text-sm font-medium text-stitch-primary transition-colors hover:bg-stitch-surface focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" role="menuitem" onclick={toggleSession}>
          {isSignedIn ? 'Log out' : 'Log in'}
        </button>
        <button class="flex min-h-11 w-full items-center rounded-lg px-3 text-left font-sans text-sm font-medium text-stitch-primary transition-colors hover:bg-stitch-surface focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" role="menuitem" onclick={() => { isProfileMenuOpen = false; onNotifications?.(); }}>
          Notifications
        </button>
        <button class="flex min-h-11 w-full items-center rounded-lg px-3 text-left font-sans text-sm font-medium text-stitch-primary transition-colors hover:bg-stitch-surface focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-stitch-primary" type="button" role="menuitem" onclick={() => { isProfileMenuOpen = false; onSettings?.(); }}>
          Settings
        </button>
      </div>
    {/if}
  </div>
</header>
