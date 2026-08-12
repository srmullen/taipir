<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { navigate } from 'svelte-routing'
  import { listUsers, getUser, createUser, patchUser, getUserBundle } from '../lib/api'
  import type { User, CreateUserRequest, PatchUserRequest, Skill } from '../lib/api/types'
  import { Button, Spinner } from '../lib/components'
  import { USERS_PATH, USER_CREATE_PATH, userViewPath, userEditPath } from '../lib/routes'

  // Per docs/adr/0023-user-web-ui.md's Variant A: a persistent sidebar
  // grouped by kind, with a detail pane that toggles its own fields inline
  // (no separate modal/overlay, unlike TaskPage). `detail` folds "nothing
  // selected" / "creating" / "viewing" / "editing" into one state instead of
  // the `pageMode` + optional `task` pair TaskPage uses, since there's no
  // props-driven create/view split here — everything happens within one
  // mounted view.
  //
  // Since ADR-0024, `detail` is route-driven: `routeName`/`routeMode` come
  // from the matched /users/... route, and every user-facing action (a
  // sidebar click, Edit, Cancel) navigates rather than assigning `detail`
  // directly — the effect below reacts to the resulting route change the
  // same way TaskPage reacts to its `name` prop.
  type DetailState =
    | { kind: 'empty' }
    | { kind: 'create' }
    | { kind: 'view'; name: string }
    | { kind: 'edit'; name: string }

  let { routeName, routeMode = 'view' }: {
    routeName?: string
    routeMode?: 'view' | 'edit' | 'create'
  } = $props()

  let users = $state<User[]>([])
  let loading = $state(true)
  let error = $state('')

  let detail = $state<DetailState>({ kind: 'empty' })
  let selectedUser = $state<User | null>(null)
  let selectedSkills = $state<Skill[]>([])
  let detailLoading = $state(false)
  let detailError = $state('')
  let submitting = $state(false)

  let createName = $state('')
  let createKind = $state('human')
  let createDescription = $state('')
  let createNameError = $state('')

  let editDescription = $state('')
  let editKind = $state('human')

  let humans = $derived(users.filter(u => u.kind === 'human'))
  let agents = $derived(users.filter(u => u.kind === 'agent'))

  onMount(refresh)

  async function refresh() {
    loading = true
    error = ''
    try {
      users = await listUsers()
    } catch (e: any) {
      error = e?.message ?? 'Failed to load users'
    } finally {
      loading = false
    }
  }

  function initials(name: string): string {
    const parts = name.split(/[\s-]+/).filter(Boolean)
    if (parts.length < 2) return name.slice(0, 2).toUpperCase()
    return (parts[0][0] + parts[1][0]).toUpperCase()
  }

  function isSelected(name: string): boolean {
    return (detail.kind === 'view' || detail.kind === 'edit') && detail.name === name
  }

  // Agents' skills live on disk under <dir>/skills/, surfaced only via the
  // bundle endpoint — humans never have any.
  async function loadSkillsFor(u: User) {
    selectedSkills = u.kind === 'agent' ? (await getUserBundle(u.name)).skills : []
  }

  // Loads and selects `name`, landing in `mode`. If it's already the loaded
  // user (e.g. we just created or edited it ourselves), skips the redundant
  // re-fetch and just switches mode — mirrors TaskPage's own `name` effect.
  async function loadUser(name: string, mode: 'view' | 'edit') {
    if (selectedUser?.name === name) {
      if (mode === 'edit') {
        editDescription = selectedUser.description ?? ''
        editKind = selectedUser.kind
      }
      detail = { kind: mode, name }
      detailError = ''
      return
    }
    detail = { kind: mode, name }
    detailError = ''
    detailLoading = true
    selectedUser = null
    selectedSkills = []
    try {
      const u = await getUser(name)
      selectedUser = u
      await loadSkillsFor(u)
      if (mode === 'edit') {
        editDescription = u.description ?? ''
        editKind = u.kind
      }
    } catch {
      detailError = `User "${name}" could not be loaded.`
    } finally {
      detailLoading = false
    }
  }

  // Drives `detail` from the route (routeName/routeMode), the same way
  // TaskPage's `name` prop drives its fetch. Every user-facing action below
  // navigates instead of assigning `detail` directly, so the URL and the
  // rendered state can never drift apart (ADR-0024).
  $effect(() => {
    const targetName = routeName
    const targetMode = routeMode
    untrack(() => {
      if (targetMode === 'create') {
        if (detail.kind !== 'create') {
          detail = { kind: 'create' }
          createName = ''
          createKind = 'human'
          createDescription = ''
          createNameError = ''
          detailError = ''
        }
        return
      }
      if (!targetName) {
        if (detail.kind !== 'empty') {
          detail = { kind: 'empty' }
          selectedUser = null
          selectedSkills = []
          detailError = ''
        }
        return
      }
      if (detail.kind === targetMode && detail.name === targetName) return
      loadUser(targetName, targetMode as 'view' | 'edit')
    })
  })

  function startCreate() {
    navigate(USER_CREATE_PATH)
  }

  function startEdit() {
    if (!selectedUser) return
    navigate(userEditPath(selectedUser.name))
  }

  // Cancels create/edit back to the prior view state — or, canceling a
  // fresh create with nothing selected yet, back to the empty state.
  function cancelDetail() {
    navigate(selectedUser ? userViewPath(selectedUser.name) : USERS_PATH)
  }

  async function submitCreate() {
    createNameError = ''
    detailError = ''
    if (!createName.trim()) {
      createNameError = 'Name is required.'
      return
    }
    submitting = true
    try {
      const req: CreateUserRequest = {
        name: createName.trim(),
        kind: createKind,
        description: createDescription.trim() || undefined,
      }
      const created = await createUser(req)
      await refresh()
      navigate(userViewPath(created.name))
    } catch (e: any) {
      detailError = e?.message ?? 'An error occurred'
    } finally {
      submitting = false
    }
  }

  async function submitEdit() {
    if (!selectedUser) return
    detailError = ''
    submitting = true
    try {
      const patch: PatchUserRequest = {}
      if (editDescription !== (selectedUser.description ?? '')) {
        patch.description = editDescription.trim() || null
      }
      if (editKind !== selectedUser.kind) {
        patch.kind = editKind
      }
      const updated = await patchUser(selectedUser.name, patch)
      selectedUser = updated
      await loadSkillsFor(updated)
      await refresh()
      navigate(userViewPath(updated.name))
    } catch (e: any) {
      detailError = e?.message ?? 'An error occurred'
    } finally {
      submitting = false
    }
  }

  // Escape reverts create/edit back to the prior view state — there's no
  // overlay to close here (unlike TaskPage's second-Escape-closes behavior),
  // since this view is mounted inline in the main content area.
  $effect(() => {
    if (detail.kind !== 'edit' && detail.kind !== 'create') return

    function onKeydown(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        e.stopPropagation()
        cancelDetail()
      }
    }

    window.addEventListener('keydown', onKeydown, true)
    return () => window.removeEventListener('keydown', onKeydown, true)
  })
</script>

<div class="users-view">
  <aside class="users-sidebar">
    <div class="sidebar-header">
      <h2>Users</h2>
      <Button variant="primary" onclick={startCreate}>+ New</Button>
    </div>

    {#if error}
      <div class="error-banner">{error}</div>
    {/if}

    {#if loading}
      <div class="center"><Spinner /></div>
    {:else}
      <div class="user-list">
        {#if humans.length}
          <div class="group-label">Humans</div>
          <ul>
            {#each humans as u (u.name)}
              <li>
                <button type="button" class="user-row" class:active={isSelected(u.name)} onclick={() => navigate(userViewPath(u.name))}>
                  <span class="avatar avatar-human">{initials(u.name)}</span>
                  {u.name}
                </button>
              </li>
            {/each}
          </ul>
        {/if}

        {#if agents.length}
          <div class="group-label">Agents</div>
          <ul>
            {#each agents as u (u.name)}
              <li>
                <button type="button" class="user-row" class:active={isSelected(u.name)} onclick={() => navigate(userViewPath(u.name))}>
                  <span class="avatar avatar-agent">{initials(u.name)}</span>
                  {u.name}
                </button>
              </li>
            {/each}
          </ul>
        {/if}

        {#if !humans.length && !agents.length}
          <div class="empty-hint">No users yet.</div>
        {/if}
      </div>
    {/if}
  </aside>

  <section class="users-detail">
    {#if detailError}
      <div class="error-banner">{detailError}</div>
    {/if}

    {#if detail.kind === 'create'}
      <div class="detail-header">
        <h3>New User</h3>
      </div>
      <label class="field">
        <span>Name</span>
        <input type="text" bind:value={createName} />
        {#if createNameError}<span class="field-error">{createNameError}</span>{/if}
      </label>
      <label class="field">
        <span>Kind</span>
        <select bind:value={createKind}>
          <option value="human">human</option>
          <option value="agent">agent</option>
        </select>
      </label>
      <label class="field">
        <span>Description</span>
        <input type="text" bind:value={createDescription} />
      </label>
      <div class="detail-actions">
        <Button variant="primary" onclick={submitCreate} disabled={submitting}>Create</Button>
        <Button variant="secondary" onclick={cancelDetail} disabled={submitting}>Cancel</Button>
      </div>
    {:else if detailLoading}
      <div class="center"><Spinner /></div>
    {:else if selectedUser && (detail.kind === 'view' || detail.kind === 'edit')}
      <div class="detail-header">
        <span class="avatar avatar-{selectedUser.kind}">{initials(selectedUser.name)}</span>
        <h3>{selectedUser.name}</h3>
        {#if detail.kind === 'view'}
          <Button variant="secondary" onclick={startEdit}>Edit</Button>
        {/if}
      </div>

      {#if detail.kind === 'edit'}
        <label class="field">
          <span>Kind</span>
          <select bind:value={editKind}>
            <option value="human">human</option>
            <option value="agent">agent</option>
          </select>
        </label>
        <label class="field">
          <span>Description</span>
          <input type="text" bind:value={editDescription} />
        </label>
        <div class="detail-actions">
          <Button variant="primary" onclick={submitEdit} disabled={submitting}>Save</Button>
          <Button variant="secondary" onclick={cancelDetail} disabled={submitting}>Cancel</Button>
        </div>
      {:else}
        <p class="user-desc">{selectedUser.description || '—'}</p>

        <table class="meta-table">
          <tbody>
            <tr><th>Kind</th><td>{selectedUser.kind}</td></tr>
            {#if selectedUser.created_at}<tr><th>Created</th><td>{selectedUser.created_at}</td></tr>{/if}
            {#if selectedUser.created_by}<tr><th>Created By</th><td>{selectedUser.created_by}</td></tr>{/if}
          </tbody>
        </table>

        {#if selectedUser.kind === 'agent'}
          <div class="skills-section">
            <h4>Skills</h4>
            {#if selectedSkills.length}
              <ul class="skills-list">
                {#each selectedSkills as s (s.name)}
                  <li class="skill-chip">{s.name}</li>
                {/each}
              </ul>
            {:else}
              <p class="empty-hint">No skills yet.</p>
            {/if}
          </div>
        {/if}
      {/if}
    {:else}
      <div class="empty-state">Select a user, or create a new one.</div>
    {/if}
  </section>
</div>

<style>
  .users-view {
    display: flex;
    flex: 1;
    min-height: 0;
    gap: 16px;
  }

  .users-sidebar {
    display: flex;
    flex-direction: column;
    width: 260px;
    flex-shrink: 0;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    overflow-y: auto;
  }

  .sidebar-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    padding: 14px 16px;
    border-bottom: 1px solid #f3f4f6;
  }

  .sidebar-header h2 {
    font-size: 1rem;
    font-weight: 700;
    color: #111827;
  }

  .user-list {
    padding: 8px;
  }

  .group-label {
    padding: 8px 8px 4px;
    font-size: 0.7rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.03em;
    color: #9ca3af;
  }

  .user-list ul {
    list-style: none;
    margin: 0;
    padding: 0;
  }

  .user-row {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    text-align: left;
    background: none;
    border: none;
    border-radius: 6px;
    padding: 8px;
    cursor: pointer;
    font-family: inherit;
    font-size: 0.875rem;
    color: #111827;
  }
  .user-row:hover { background: #f3f4f6; }
  .user-row.active { background: #eff6ff; color: #1d4ed8; font-weight: 600; }

  .empty-hint {
    padding: 8px;
    font-size: 0.8rem;
    color: #9ca3af;
  }

  .users-detail {
    flex: 1;
    min-width: 0;
    display: flex;
    flex-direction: column;
    gap: 16px;
    padding: 24px;
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    overflow-y: auto;
  }

  .detail-header {
    display: flex;
    align-items: center;
    gap: 10px;
  }

  .detail-header h3 {
    flex: 1;
    font-size: 1.25rem;
    font-weight: 700;
    color: #111827;
  }

  .empty-state {
    color: #9ca3af;
    font-size: 0.9rem;
  }

  .error-banner {
    background: #fee2e2;
    color: #991b1b;
    padding: 10px 14px;
    border-radius: 6px;
    font-size: 0.875rem;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
    max-width: 360px;
    font-size: 0.875rem;
    color: #6b7280;
  }

  .field input,
  .field select {
    padding: 6px 10px;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    font-size: 0.875rem;
    font-family: inherit;
    color: #111827;
    background: #fff;
  }

  .field-error {
    display: block;
    font-size: 0.8rem;
    color: #dc2626;
    margin-top: 2px;
  }

  .detail-actions {
    display: flex;
    gap: 8px;
  }

  .user-desc {
    margin: 0;
    color: #374151;
    font-size: 0.9rem;
  }

  .meta-table {
    border-collapse: collapse;
    font-size: 0.875rem;
  }

  .meta-table th {
    text-align: left;
    padding: 6px 12px 6px 0;
    color: #6b7280;
    font-weight: 500;
    width: 120px;
    vertical-align: top;
  }

  .meta-table td {
    padding: 6px 0;
    color: #111827;
  }

  .meta-table tr + tr th,
  .meta-table tr + tr td {
    border-top: 1px solid #f3f4f6;
  }

  .skills-section h4 {
    font-size: 0.875rem;
    font-weight: 600;
    color: #6b7280;
    margin: 0 0 8px;
  }

  .skills-list {
    display: flex;
    flex-wrap: wrap;
    gap: 6px;
    list-style: none;
    margin: 0;
    padding: 0;
  }

  .skill-chip {
    background: #ede9fe;
    color: #6d28d9;
    border-radius: 9999px;
    padding: 3px 10px;
    font-size: 0.8rem;
    font-weight: 500;
  }

  .avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    border-radius: 9999px;
    font-size: 0.65rem;
    font-weight: 600;
    flex-shrink: 0;
  }
  .avatar-human { background: #dbeafe; color: #1e40af; }
  .avatar-agent { background: #ede9fe; color: #6d28d9; }

  .detail-header .avatar {
    width: 28px;
    height: 28px;
    font-size: 0.75rem;
  }

  .center {
    display: flex;
    justify-content: center;
    padding: 40px 0;
  }
</style>
