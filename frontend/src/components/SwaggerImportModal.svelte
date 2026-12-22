<script lang="ts">
  // SwaggerImportModal — drop or pick an OpenAPI 2.0/3.0 spec file (JSON or
  // YAML). Calls ImportSwagger on the Go side to get a list of request
  // templates, shows them in a checkable list, then saves the selected ones
  // via SaveRequest. Hands the persisted requests back to the parent through
  // `onImported`.
  import { X, CircleNotch, FileArrowUp, Warning } from 'phosphor-svelte';
  import { ImportSwagger, SaveRequest } from '../../wailsjs/go/main/App.js';
  import { main } from '../../wailsjs/go/models';

  export let open = false;
  export let onImported: (reqs: main.SavedRequest[]) => void = () => {};

  // Plain object type — avoids inheriting the class's `convertValues` method
  // which makes spread operations produce an incompatible type.
  type ParsedReq = {
    selected: boolean;
    id: string;
    name: string;
    method: string;
    url: string;
    headers: main.HeaderKV[];
    body: string;
    createdAt: string;
    updatedAt: string;
  };

  let inputEl: HTMLInputElement | null = null;
  let parsing = false;
  let saving = false;
  let error = '';
  let dragActive = false;
  let parsed: ParsedReq[] = [];

  // Reset every time the modal opens.
  $: if (open) {
    error = '';
    dragActive = false;
    parsed = [];
    parsing = false;
    saving = false;
  }

  function close() {
    if (parsing || saving) return;
    open = false;
  }

  function pickFile() {
    error = '';
    inputEl?.click();
  }

  async function processFile(file: File) {
    parsing = true;
    error = '';
    parsed = [];
    try {
      const text = await file.text();
      const raw = (await ImportSwagger(text)) as unknown as ParsedReq[];
      const results: ParsedReq[] = Array.isArray(raw) ? raw : [];
      if (results.length === 0) {
        error = 'No endpoints found in the spec.';
        return;
      }
      parsed = results.map((r) => ({
        selected: true,
        id: r.id ?? '',
        name: r.name ?? '',
        method: r.method ?? 'GET',
        url: r.url ?? '',
        headers: r.headers ?? [],
        body: r.body ?? '',
        createdAt: r.createdAt ?? '',
        updatedAt: r.updatedAt ?? '',
      }));
    } catch (e: any) {
      error = typeof e === 'string' ? e : e?.message ?? String(e);
    } finally {
      parsing = false;
    }
  }

  async function onFile(e: Event) {
    const input = e.target as HTMLInputElement;
    const file = input.files?.[0];
    input.value = '';
    if (!file) return;
    await processFile(file);
  }

  function onDragOver(e: DragEvent) {
    e.preventDefault();
    if (parsing || saving) return;
    dragActive = true;
  }

  function onDragLeave(e: DragEvent) {
    e.preventDefault();
    dragActive = false;
  }

  async function onDrop(e: DragEvent) {
    e.preventDefault();
    dragActive = false;
    if (parsing || saving) return;
    const file = e.dataTransfer?.files?.[0];
    if (!file) return;
    await processFile(file);
  }

  function selectAll() {
    parsed = parsed.map((r): ParsedReq => ({ ...r, selected: true }));
  }

  function selectNone() {
    parsed = parsed.map((r): ParsedReq => ({ ...r, selected: false }));
  }

  function toggleRow(i: number) {
    const next = parsed.map((r): ParsedReq => ({ ...r }));
    next[i] = { ...next[i], selected: !next[i].selected };
    parsed = next;
  }

  $: selectedCount = parsed.filter((r) => r.selected).length;

  async function importSelected() {
    const toSave = parsed.filter((r) => r.selected);
    if (toSave.length === 0) return;
    saving = true;
    error = '';
    const saved: main.SavedRequest[] = [];
    try {
      for (const r of toSave) {
        const req = main.SavedRequest.createFrom({
          id: '',
          name: r.name,
          method: r.method,
          url: r.url,
          headers: r.headers ?? [],
          body: r.body ?? '',
          createdAt: '',
          updatedAt: '',
        });
        const persisted = await SaveRequest(req);
        saved.push(persisted);
      }
      onImported(saved);
      open = false;
    } catch (e: any) {
      error = typeof e === 'string' ? e : e?.message ?? String(e);
    } finally {
      saving = false;
    }
  }

  function onWindowKey(e: KeyboardEvent) {
    if (open && e.key === 'Escape') close();
  }
</script>

<svelte:window on:keydown={onWindowKey} />

{#if open}
  <div class="modal-backdrop" on:click|self={close} role="presentation">
    <div class="modal swagger-modal" role="dialog" aria-modal="true" aria-label="Import from Swagger / OpenAPI">
      <div class="modal-head">
        <h3 class="modal-title">Import from Swagger / OpenAPI</h3>
        <button class="modal-close" type="button" on:click={close} title="Close" disabled={parsing || saving}>
          <X size={14} weight="duotone" />
        </button>
      </div>

      <div class="modal-body">
        <!-- Outside the {#if} so "Pick different file" can reach it too. -->
        <input
          type="file"
          accept=".json,.yaml,.yml,application/json,text/yaml,text/plain"
          class="hidden-file-input"
          bind:this={inputEl}
          on:change={onFile}
        />

        {#if parsed.length === 0}
          <!-- Drop zone -->
          <p class="sw-lede">
            Drop an <strong>OpenAPI 2.0</strong> or <strong>3.0</strong> spec (JSON or YAML). LoadCell will generate a saved request for each endpoint you select.
          </p>

          <div
            class="sw-dropzone"
            class:active={dragActive}
            class:busy={parsing}
            on:dragover={onDragOver}
            on:dragleave={onDragLeave}
            on:drop={onDrop}
            on:click={pickFile}
            on:keydown={(e) => { if (e.key === 'Enter' || e.key === ' ') { e.preventDefault(); pickFile(); }}}
            role="button"
            tabindex="0"
            aria-label="Drop a spec file or click to browse"
          >
            <div class="sw-dz-icon" aria-hidden="true">
              {#if parsing}
                <CircleNotch size={28} class="spin" />
              {:else}
                <FileArrowUp size={28} weight="duotone" />
              {/if}
            </div>
            <div class="sw-dz-main">
              {#if parsing}
                Parsing spec…
              {:else if dragActive}
                Release to import
              {:else}
                <strong>Drop spec file here</strong> or <span class="sw-dz-link">click to browse</span>
              {/if}
            </div>
            <div class="sw-dz-hint">.json · .yaml · .yml</div>
          </div>

          {#if error}
            <p class="sw-error" role="alert">
              <Warning size={13} weight="duotone" />
              {error}
            </p>
          {/if}

          <div class="sw-formats">
            <div class="sw-fmt">
              <span class="sw-fmt-name">Swagger 2.0</span>
              <span class="sw-fmt-hint">JSON or YAML with <code>"swagger": "2.0"</code></span>
            </div>
            <div class="sw-fmt">
              <span class="sw-fmt-name">OpenAPI 3.x</span>
              <span class="sw-fmt-hint">JSON or YAML with <code>"openapi": "3.x"</code></span>
            </div>
          </div>

        {:else}
          <!-- Endpoint selection list -->
          <div class="sw-list-head">
            <span class="sw-list-title">{parsed.length} endpoint{parsed.length === 1 ? '' : 's'} found</span>
            <div class="sw-list-actions">
              <button type="button" class="sw-sel-btn" on:click={selectAll}>All</button>
              <button type="button" class="sw-sel-btn" on:click={selectNone}>None</button>
              <button
                type="button"
                class="sw-pick-btn"
                on:click={pickFile}
                disabled={saving}
                title="Load a different file"
              >Pick different file…</button>
            </div>
          </div>

          <div class="sw-list">
            {#each parsed as req, i}
              <label class="sw-row" class:checked={req.selected}>
                <input
                  type="checkbox"
                  class="sw-checkbox"
                  checked={req.selected}
                  on:change={() => toggleRow(i)}
                  disabled={saving}
                />
                <span class="method m-{req.method.toLowerCase()}">{req.method}</span>
                <span class="sw-row-name">{req.name}</span>
                <span class="sw-row-url" title={req.url}>{req.url}</span>
                {#if (req.headers?.filter(h => h.key) ?? []).length > 0}
                  <span class="sw-row-meta">{req.headers.filter(h => h.key).length}H</span>
                {/if}
                {#if req.body}
                  <span class="sw-row-meta">body</span>
                {/if}
              </label>
            {/each}
          </div>

          {#if error}
            <p class="sw-error" role="alert">
              <Warning size={13} weight="duotone" />
              {error}
            </p>
          {/if}

          <p class="sw-path-note">
            <strong>Path parameters</strong> like <code>{'{id}'}</code> are imported as <code>{'{{id}}'}</code> — define them in the <strong>Variables</strong> panel to fill them in at test time.
          </p>
        {/if}
      </div>

      <div class="modal-foot">
        <button class="btn btn-ghost" type="button" on:click={close} disabled={parsing || saving}>
          Cancel
        </button>
        {#if parsed.length > 0}
          <button
            class="btn btn-primary"
            type="button"
            on:click={importSelected}
            disabled={saving || selectedCount === 0}
          >
            {#if saving}
              <span class="btn-spin"><CircleNotch size={13} weight="duotone" /></span>
              Saving…
            {:else}
              Import {selectedCount} request{selectedCount === 1 ? '' : 's'}
            {/if}
          </button>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .swagger-modal {
    width: min(760px, 92vw);
  }

  .sw-lede {
    margin: 0;
    font-size: 13px;
    line-height: 1.55;
    color: var(--muted);
  }
  .sw-lede strong {
    color: var(--text);
    font-weight: 600;
  }

  /* ── Drop zone ─────────────────────────────────────────────── */
  .sw-dropzone {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 8px;
    padding: 28px 18px;
    border: 1.5px dashed var(--line-strong);
    border-radius: 6px;
    background: var(--inset);
    color: var(--muted);
    cursor: pointer;
    text-align: center;
    transition: border-color 120ms ease, background 120ms ease, color 120ms ease;
    user-select: none;
  }
  .sw-dropzone:hover:not(.busy),
  .sw-dropzone:focus-visible {
    border-color: var(--accent);
    color: var(--text);
    outline: none;
  }
  .sw-dropzone.active {
    border-color: var(--accent-strong);
    background: rgba(159, 184, 173, 0.14);
    color: var(--text);
  }
  .sw-dropzone.busy { cursor: default; }

  .sw-dz-icon {
    color: var(--accent-strong);
    display: inline-flex;
  }
  .sw-dz-main {
    font-size: 13.5px;
    line-height: 1.4;
  }
  .sw-dz-main strong { color: var(--text); font-weight: 600; }
  .sw-dz-link {
    color: var(--accent-strong);
    text-decoration: underline;
    text-underline-offset: 2px;
  }
  .sw-dz-hint {
    font-size: 11px;
    color: var(--muted-2, var(--muted));
    letter-spacing: 0.02em;
  }

  /* ── Error ─────────────────────────────────────────────────── */
  .sw-error {
    display: flex;
    align-items: flex-start;
    gap: 6px;
    color: #c0563b;
    font-size: 12px;
    margin: 0;
    padding: 8px 10px;
    line-height: 1.5;
    word-break: break-word;
    background: rgba(192, 86, 59, 0.08);
    border: 1px solid rgba(192, 86, 59, 0.25);
    border-radius: 4px;
  }

  /* ── Format chips ──────────────────────────────────────────── */
  .sw-formats {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: 8px;
  }
  .sw-fmt {
    padding: 10px 12px;
    background: var(--inset);
    border: 1px solid var(--line);
    border-radius: 4px;
    display: flex;
    flex-direction: column;
    gap: 4px;
  }
  .sw-fmt-name {
    font-size: 11.5px;
    font-weight: 700;
    color: var(--text);
    text-transform: uppercase;
    letter-spacing: 0.04em;
  }
  .sw-fmt-hint {
    font-size: 11.5px;
    color: var(--muted);
  }
  .sw-fmt-hint code {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 11px;
    padding: 1px 4px;
    background: rgba(20, 30, 25, 0.06);
    border-radius: 3px;
    color: var(--text);
  }

  /* ── Endpoint list ─────────────────────────────────────────── */
  .sw-list-head {
    display: flex;
    align-items: center;
    gap: 8px;
  }
  .sw-list-title {
    font-size: 12px;
    color: var(--muted);
    flex: 1;
  }
  .sw-list-actions {
    display: flex;
    align-items: center;
    gap: 4px;
  }
  .sw-sel-btn {
    appearance: none;
    background: transparent;
    border: 1px solid var(--line-strong);
    border-radius: 3px;
    color: var(--muted);
    font: inherit;
    font-size: 11px;
    padding: 2px 8px;
    cursor: pointer;
    transition: background 100ms;
  }
  .sw-sel-btn:hover {
    background: rgba(72, 89, 65, 0.08);
    color: var(--text);
  }
  .sw-pick-btn {
    appearance: none;
    background: transparent;
    border: 1px solid var(--line-strong);
    border-radius: 3px;
    color: var(--muted);
    font: inherit;
    font-size: 11px;
    padding: 2px 8px;
    cursor: pointer;
    margin-left: 4px;
    transition: background 100ms;
  }
  .sw-pick-btn:hover:not(:disabled) {
    background: rgba(72, 89, 65, 0.08);
    color: var(--text);
  }
  .sw-pick-btn:disabled { opacity: 0.4; cursor: not-allowed; }

  .sw-list {
    display: flex;
    flex-direction: column;
    gap: 2px;
    max-height: 340px;
    overflow-y: auto;
    border: 1px solid var(--line);
    border-radius: 5px;
    background: var(--inset);
    padding: 4px;
  }
  .sw-row {
    display: grid;
    grid-template-columns: 18px auto 1fr auto auto;
    align-items: center;
    gap: 8px;
    padding: 6px 8px;
    border-radius: 4px;
    cursor: pointer;
    border: 1px solid transparent;
    transition: background 80ms;
    user-select: none;
  }
  .sw-row:hover { background: rgba(72, 89, 65, 0.06); }
  .sw-row.checked { background: rgba(159, 184, 173, 0.12); border-color: rgba(159, 184, 173, 0.3); }
  .sw-checkbox { width: 14px; height: 14px; cursor: pointer; accent-color: var(--accent); }
  .sw-row-name {
    font-size: 12.5px;
    font-weight: 500;
    color: var(--text);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sw-row-url {
    font-size: 11px;
    color: var(--muted);
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }
  .sw-row-meta {
    font-size: 10px;
    padding: 1px 5px;
    background: rgba(72, 89, 65, 0.08);
    border: 1px solid var(--line);
    border-radius: 3px;
    color: var(--muted);
    font-weight: 500;
    white-space: nowrap;
  }

  /* ── Path-param tip ────────────────────────────────────────── */
  .sw-path-note {
    margin: 0;
    padding: 10px 12px;
    background: var(--inset);
    border: 1px solid var(--line);
    border-left: 3px solid rgba(72, 89, 65, 0.35);
    border-radius: 4px;
    font-size: 11.5px;
    line-height: 1.55;
    color: var(--muted);
  }
  .sw-path-note strong { color: var(--text); font-weight: 600; }
  .sw-path-note code {
    font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
    font-size: 11px;
    padding: 1px 4px;
    background: rgba(20, 30, 25, 0.06);
    border-radius: 3px;
    color: var(--text);
  }

  .hidden-file-input {
    position: absolute;
    width: 1px;
    height: 1px;
    opacity: 0;
    pointer-events: none;
  }

  /* global spin animation reuse */
  :global(.spin) { animation: sw-spin 0.9s linear infinite; }
  @keyframes sw-spin { to { transform: rotate(360deg); } }
</style>
