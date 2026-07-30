const POLL_INTERVAL_MS = 5000

// Silently re-runs `fetchSilent` every POLL_INTERVAL_MS, skipping ticks
// while the tab is hidden (Page Visibility API) or `shouldSkip()` says so,
// and refetching immediately when the tab regains visibility. Call from a
// Svelte `$effect` and return its cleanup: `$effect(() => startPolling(...))`.
export function startPolling(fetchSilent: () => void, shouldSkip: () => boolean = () => false): () => void {
  function onVisibilityChange() {
    if (!document.hidden) fetchSilent()
  }
  function tick() {
    if (document.hidden || shouldSkip()) return
    fetchSilent()
  }
  document.addEventListener('visibilitychange', onVisibilityChange)
  const interval = setInterval(tick, POLL_INTERVAL_MS)
  return () => {
    document.removeEventListener('visibilitychange', onVisibilityChange)
    clearInterval(interval)
  }
}
