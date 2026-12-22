<script lang="ts">
  // VariablesPanel — Postman-style environment variables stored in
  // localStorage. Any {{name}} that matches a defined, enabled variable is
  // substituted before a request is sent or a load test is started. Built-in
  // tokens ({{uuid}}, {{seq}}, {{nowMs}}, {{randInt:…}}) are NOT affected —
  // they are handled downstream by the Go engine.
  //
  // The parent reads `variables` back out via two-way binding so the active
  // variable set is always in sync with what's displayed here.
  import { X, Plus, Trash, Warning } from 'phosphor-svelte';
  import type { Variable } from '../types';

  export let open = false;
  export let variables: Variable[] = [];

  // Local editable copy — committed back to `variables` on every change so the
  // parent stays in sync reactively.
  let rows: Variable[] = [];

  // "Clear all" needs a second click. window.confirm() always returns false
  // in the macOS webview, which has no handler for JS dialogs.
  let confirmClear = false;
  let confirmTimer: ReturnType<typeof setTimeout> | undefined;

  // Sync local rows from the prop when the modal opens. This goes through a
  // function so `open` is the only reactive dependency: if `variables` were
  // one too, every commit() would reset the rows and drop unnamed ones.
  function syncOnOpen(isOpen: boolean) {
    if (!isOpen) return;
    confirmClear = false;
    rows = variables.map((v) => ({ ...v }));
    if (rows.length === 0) rows = [{ name: '', value: '', enabled: true }];
  }
  $: syncOnOpen(open);

  function close() {
    open = false;
  }

  function addRow() {
    rows = [...rows, { name: '', value: '', enabled: true }];
    commit();
  }

  function removeRow(i: number) {
    rows = rows.filter((_, idx) => idx !== i);
    if (rows.length === 0) rows = [{ name: '', value: '', enabled: true }];
    commit();
  }

  function toggleRow(i: number) {
    rows[i] = { ...rows[i], enabled: !rows[i].enabled };
    rows = rows;
    commit();
  }

  function commit() {
    // Persist to parent (which persists to localStorage).
    variables = rows.filter((r) => r.name.trim() !== '').map((r) => ({
      name: r.name.trim(),
      value: r.value,
      enabled: r.enabled,
    }));
  }

  function clearAll() {
    clearTimeout(confirmTimer);
    if (!confirmClear) {
      confirmClear = true;
      // A timeout, not blur: the macOS webview doesn't focus clicked buttons.
      confirmTimer = setTimeout(() => (confirmClear = false), 3000);
      return;
    }
    confirmClear = false;
    rows = [{ name: '', value: '', enabled: true }];
    commit();
  }

  // Check for duplicate names among enabled vars.
  $: duplicates = (() => {
    const seen = new Set<string>();
    const dups = new Set<string>();
    for (const r of rows) {
      const n = r.name.trim();
      if (!n) continue;
      if (seen.has(n)) dups.add(n);
      seen.add(n);
    }
    return dups;
  })();

  $: activeCount = rows.filter((r) => r.name.trim() && r.enabled).length;

  function onWindowKey(e: KeyboardEvent) {
    if (open && e.key === 'Escape') close();
  }
</script>

<svelte:window on:keydown={onWindowKey} />

{#if open}
  <div class="modal-backdrop" on:click|self={close} role="presentation">
    <div class="modal vars-modal" role="dialog" aria-modal="true" aria-label="Variables">
      <div class="modal-head">
        <h3 class="modal-title">
          Variables
          {#if activeCount > 0}
            <span class="vars-active-badge">{activeCount} active</span>
          {/if}
        </h3>
        <button class="modal-close" type="button" on:click={close} title="Close">
          <X size={14} weight="duotone" />
        </button>
      </div>

      <div class="modal-body">
        <p class="vars-lede">
          Use <code>{'{{name}}'}</code> anywhere in the URL, headers, or body.
          Variables are substituted statically before the request is sent — great for base URLs, IDs, or tokens that stay constant across a load test.
          Dynamic per-request values still use <code>{'{{uuid}}'}</code>, <code>{'{{seq}}'}</code>, etc.
        </p>

        <div class="vars-table">
          <div class="vars-table-head">
            <span></span>
            <span class="vth-col">Variable name</span>
            <span class="vth-col">Value</span>
            <span></span>
          </div>

          {#each rows as row, i (i)}
            {@const isDup = row.name.trim() !== '' && duplicates.has(row.name.trim())}
            <div class="vars-row" class:disabled={!row.enabled} class:dup={isDup}>
              <label class="vars-toggle" title={row.enabled ? 'Disable' : 'Enable'}>
                <input
                  type="checkbox"
                  checked={row.enabled}
                  on:change={() => toggleRow(i)}
                />
              </label>

              <div class="vars-name-wrap">
                <input
                  type="text"
                  class="vars-input vars-name"
                  class:err={isDup}
                  placeholder="variableName"
                  bind:value={row.name}
                  on:input={commit}
                  spellcheck="false"
                  autocomplete="off"
                />
                {#if isDup}
                  <Warning size={12} class="vars-warn-icon" />
                {/if}
              </div>

              <input
                type="text"
                class="vars-input vars-value"
                placeholder="value"
                bind:value={row.value}
                on:input={commit}
                spellcheck="false"
                autocomplete="off"
              />

              <button
                type="button"
                class="vars-del"
                on:click={() => removeRow(i)}
                title="Remove variable"
              >
                <Trash size={13} weight="duotone" />
              </button>
            </div>
          {/each}
        </div>

        {#if duplicates.size > 0}
          <p class="vars-dup-warn" role="alert">
            <Warning size={12} weight="duotone" />
            Duplicate variable names — the last matching row will win. Consider removing or renaming duplicates.
          </p>
        {/if}

        <div class="vars-actions-row">
          <button type="button" class="btn btn-ghost vars-add-btn" on:click={addRow}>
            <Plus size={12} weight="duotone" /> Add variable
          </button>
          {#if rows.some(r => r.name.trim())}
            <button type="button" class="vars-clear-btn" on:click={clearAll}>
              {confirmClear ? 'Click again to clear' : 'Clear all'}
            </button>
          {/if}
        </div>

        <div class="vars-examples">
          <div class="vars-ex-head">Example</div>
          <div class="vars-ex-row">
            <span class="vars-ex-name">baseUrl</span>
            <span class="vars-ex-arrow">→</span>
            <span class="vars-ex-val">https://api.example.com</span>
            <span class="vars-ex-use">Use as <code>{'{{baseUrl}}'}/users</code></span>
          </div>
          <div class="vars-ex-row">
            <span class="vars-ex-name">userId</span>
            <span class="vars-ex-arrow">→</span>
            <span class="vars-ex-val">42</span>
            <span class="vars-ex-use">Use as <code>/users/{'{{userId}}'}</code></span>
          </div>
          <div class="vars-ex-row">
            <span class="vars-ex-name">token</span>
            <span class="vars-ex-arrow">→</span>
            <span class="vars-ex-val">Bearer eyJhbGci…</span>
            <span class="vars-ex-use">Use in <code>Authorization</code> header</span>
          </div>
        </div>
      </div>

      <div class="modal-foot">
        <button class="btn btn-primary" type="button" on:click={close}>Done</button>
      </div>
    </div>
  </div>
{/if}

<style>
  .vars-modal {
    width: min(680px, 92vw);
  }

  /* ── Lede ─────────────────────────────────────────────────── */
  .vars-lede {
    margin: 0;
    font-size: 12.5px;
    line-height: 1.6;
    color: var(--muted);
  }
  .vars-lede code {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 11.5px;
    padding: 1px 4px;
    background: rgba(20, 30, 25, 0.06);
    border-radius: 3px;
    color: var(--accent-strong);
  }

  /* ── Active badge ─────────────────────────────────────────── */
  .vars-active-badge {
    display: inline-block;
    font-size: 10px;
    font-weight: 600;
    padding: 2px 7px;
    background: rgba(72, 89, 65, 0.12);
    border: 1px solid rgba(72, 89, 65, 0.20);
    border-radius: 10px;
    color: var(--accent-strong);
    margin-left: 8px;
    vertical-align: middle;
    letter-spacing: 0.02em;
  }

  /* ── Table ────────────────────────────────────────────────── */
  .vars-table {
    display: flex;
    flex-direction: column;
    gap: 2px;
  }
  .vars-table-head {
    display: grid;
    grid-template-columns: 24px 1fr 1fr 28px;
    gap: 8px;
    padding: 0 8px 4px;
  }
  .vth-col {
    font-size: 10px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--muted);
    font-weight: 600;
  }

  .vars-row {
    display: grid;
    grid-template-columns: 24px 1fr 1fr 28px;
    gap: 8px;
    align-items: center;
    padding: 4px 8px;
    border-radius: 5px;
    background: var(--inset);
    border: 1px solid var(--line);
    transition: border-color 80ms;
  }
  .vars-row:hover { border-color: var(--line-strong); }
  .vars-row.disabled { opacity: 0.55; }
  .vars-row.dup { border-color: rgba(192, 86, 59, 0.35); background: rgba(192, 86, 59, 0.04); }

  .vars-toggle input[type="checkbox"] {
    width: 14px;
    height: 14px;
    cursor: pointer;
    accent-color: var(--accent);
    display: block;
  }

  .vars-name-wrap {
    position: relative;
    display: flex;
    align-items: center;
  }
  .vars-input {
    width: 100%;
    height: 30px;
    padding: 0 8px;
    background: transparent;
    border: 1px solid transparent;
    border-radius: 3px;
    font: inherit;
    font-size: 12.5px;
    color: var(--text);
    outline: none;
    transition: border-color 100ms, background 100ms;
  }
  .vars-input:focus {
    background: var(--bg);
    border-color: var(--accent);
    box-shadow: 0 0 0 2px rgba(72, 89, 65, 0.12);
  }
  .vars-input.err { border-color: rgba(192, 86, 59, 0.5); }
  .vars-name {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 12px;
    color: var(--accent-strong);
    padding-right: 24px;
  }
  .vars-value { color: var(--text); }

  :global(.vars-warn-icon) {
    position: absolute;
    right: 6px;
    color: #c0563b;
    pointer-events: none;
    flex-shrink: 0;
  }

  .vars-del {
    appearance: none;
    background: transparent;
    border: none;
    color: var(--muted);
    width: 24px;
    height: 24px;
    border-radius: 3px;
    cursor: pointer;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    transition: background 100ms, color 100ms;
    padding: 0;
  }
  .vars-del:hover {
    background: rgba(120, 50, 50, 0.10);
    color: var(--err);
  }

  /* ── Dup warning ──────────────────────────────────────────── */
  .vars-dup-warn {
    display: flex;
    align-items: center;
    gap: 6px;
    margin: 0;
    padding: 8px 10px;
    font-size: 11.5px;
    color: #c0563b;
    background: rgba(192, 86, 59, 0.07);
    border: 1px solid rgba(192, 86, 59, 0.22);
    border-radius: 4px;
    line-height: 1.5;
  }

  /* ── Actions row ─────────────────────────────────────────── */
  .vars-actions-row {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .vars-add-btn {
    height: 30px;
    font-size: 12px;
    padding: 0 10px;
  }
  .vars-clear-btn {
    appearance: none;
    background: transparent;
    border: none;
    font: inherit;
    font-size: 11.5px;
    color: var(--muted);
    cursor: pointer;
    text-decoration: underline;
    text-underline-offset: 2px;
    padding: 0;
    margin-left: auto;
  }
  .vars-clear-btn:hover { color: var(--err); }

  /* ── Examples ────────────────────────────────────────────── */
  .vars-examples {
    padding: 12px;
    background: var(--inset);
    border: 1px solid var(--line);
    border-radius: 5px;
    display: flex;
    flex-direction: column;
    gap: 8px;
  }
  .vars-ex-head {
    font-size: 10.5px;
    text-transform: uppercase;
    letter-spacing: 0.05em;
    color: var(--muted);
    font-weight: 600;
  }
  .vars-ex-row {
    display: grid;
    grid-template-columns: 90px 14px 1fr 1fr;
    align-items: center;
    gap: 6px;
    font-size: 12px;
  }
  .vars-ex-name {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    color: var(--accent-strong);
    font-weight: 600;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .vars-ex-arrow { color: var(--muted); font-size: 11px; }
  .vars-ex-val {
    color: var(--text);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 11.5px;
  }
  .vars-ex-use {
    color: var(--muted);
    font-size: 11px;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .vars-ex-use code {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 11px;
    padding: 1px 4px;
    background: rgba(20, 30, 25, 0.06);
    border-radius: 3px;
    color: var(--text);
  }
</style>
