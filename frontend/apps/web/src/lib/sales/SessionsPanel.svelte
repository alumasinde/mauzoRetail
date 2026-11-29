<script lang="ts">
  import { ApiError } from '@mauzoretail/api-client';
  import type { CashMovement, CashSession, SessionTotals } from '@mauzoretail/types';
  import { Badge, Button, DataTable, Modal, toast } from '@mauzoretail/ui';
  import { api } from '#lib/api.ts';
  import { fmtDate, fmtMoney, tone } from '#lib/purchasing/util.ts';

  // Sessions tab: till cash sessions with variance + supervisor review.
  interface Props {
    rows: CashSession[];
    loading: boolean;
    busy: string | null;
    canReview: boolean;
    onreviewed?: () => void;
  }
  let { rows, loading, busy, canReview, onreviewed }: Props = $props();

  const columns = [
    { key: 'opened_at', label: 'Opened', width: '140px' },
    { key: 'terminal', label: 'Terminal', width: '140px' },
    { key: 'user', label: 'Cashier', width: '140px' },
    { key: 'float', label: 'Float', width: '100px', align: 'right' as const },
    { key: 'expected_cash', label: 'Expected', width: '110px', align: 'right' as const },
    { key: 'variance', label: 'Variance', width: '100px', align: 'right' as const },
    { key: 'status', label: 'Status', width: '95px' },
    { key: 'actions', label: '', width: '140px', align: 'right' as const },
  ];

  let detail = $state<CashSession | null>(null);
  let detailOpen = $state(false);
  let totals = $state<SessionTotals | null>(null);
  let moves = $state<CashMovement[]>([]);
  let note = $state('');
  let reviewing = $state(false);

  async function openDetail(s: CashSession) {
    detail = s;
    detailOpen = true;
    totals = null;
    moves = [];
    note = '';
    try {
      [totals, moves] = await Promise.all([
        api.get<SessionTotals>(`/api/v1/pos/sessions/${s.id}/totals`),
        api.get<CashMovement[]>(`/api/v1/pos/sessions/${s.id}/movements`),
      ]);
    } catch {
      /* totals need pos.session.review — hide silently */
    }
  }

  async function review() {
    if (!detail) return;
    reviewing = true;
    try {
      detail = await api.post<CashSession>(`/api/v1/pos/sessions/${detail.id}/review`, { note });
      toast.success('Session reviewed');
      onreviewed?.();
    } catch (e) {
      toast.error(e instanceof ApiError ? e.message : 'Review failed');
    } finally {
      reviewing = false;
    }
  }
</script>

<DataTable {columns} {rows} rowKey={(r) => r.id} {loading} empty="No cash sessions yet.">
  {#snippet cell(row, col)}
    {#if col.key === 'opened_at'}
      {fmtDate(row.opened_at)}
    {:else if col.key === 'float'}
      {fmtMoney(row.float)}
    {:else if col.key === 'expected_cash'}
      {row.expected_cash ? fmtMoney(row.expected_cash) : '—'}
    {:else if col.key === 'variance'}
      <span
        class:over={!!row.variance && !row.variance.startsWith('-') && row.variance !== '0'}
        class:under={!!row.variance?.startsWith('-')}
      >
        {row.variance ? fmtMoney(row.variance) : '—'}
      </span>
    {:else if col.key === 'status'}
      <Badge tone={tone(row.status)}>{row.status}</Badge>
    {:else if col.key === 'actions'}
      <Button size="sm" variant="ghost" onclick={() => openDetail(row)}>View</Button>
    {/if}
  {/snippet}
</DataTable>

<Modal
  bind:open={detailOpen}
  title={detail ? `Session ${detail.id.slice(-6)}` : 'Session'}
  onclose={() => (detail = null)}
  size="lg"
>
  {#if detail}
    <div class="meta">
      <Badge tone={tone(detail.status)}>{detail.status}</Badge>
      <span>{detail.branch} · {detail.terminal} · {detail.user}</span>
    </div>
    {#if totals}
      <div class="tots">
        <div><span class="lbl">Cash</span><strong>{fmtMoney(totals.cash)}</strong></div>
        <div><span class="lbl">M-Pesa</span><strong>{fmtMoney(totals.mpesa)}</strong></div>
        <div><span class="lbl">Card</span><strong>{fmtMoney(totals.card)}</strong></div>
        <div><span class="lbl">Expected cash</span><strong>{fmtMoney(totals.expected_cash)}</strong></div>
        {#if detail.counted_cash}
          <div><span class="lbl">Counted</span><strong>{fmtMoney(detail.counted_cash)}</strong></div>
          <div><span class="lbl">Variance</span><strong>{fmtMoney(detail.variance ?? '0')}</strong></div>
        {/if}
      </div>
    {/if}
    {#if moves.length > 0}
      <h4>Movements</h4>
      {#each moves as m, i (i)}
        <div class="mv">
          <span class="k">{m.kind.replace('_', ' ')}</span>
          <span>{fmtMoney(m.amount)}</span>
          <span class="muted">{m.reason}</span>
        </div>
      {/each}
    {/if}
    {#if detail.status === 'closed' && canReview}
      <div class="rev">
        <input placeholder="Review note (variance follow-up)" bind:value={note} />
        <Button onclick={review} disabled={reviewing || busy !== null}>
          {reviewing ? 'Reviewing…' : 'Mark reviewed'}
        </Button>
      </div>
    {/if}
    {#if detail.review_note}
      <p class="note"><span class="lbl">Review</span>{detail.review_note}</p>
    {/if}
  {/if}
</Modal>

<style>
  .meta {
    display: flex;
    align-items: center;
    gap: 8px;
    margin-bottom: 10px;
    font-size: 0.9rem;
  }
  .tots {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 10px;
    margin-bottom: 10px;
  }
  .lbl {
    display: block;
    font-size: 0.75rem;
    color: var(--muted, #6b7280);
  }
  h4 {
    margin: 8px 0 4px;
    font-size: 0.85rem;
  }
  .mv {
    display: grid;
    grid-template-columns: 80px 90px 1fr;
    gap: 8px;
    font-size: 0.85rem;
    padding: 3px 0;
  }
  .mv .k {
    font-weight: 600;
    text-transform: capitalize;
  }
  .rev {
    display: flex;
    gap: 8px;
    margin-top: 10px;
    border-top: 1px solid var(--border, #e3e5e8);
    padding-top: 10px;
  }
  .rev input {
    flex: 1;
    padding: 7px 9px;
    border: 1px solid var(--border, #d4d7db);
    border-radius: 6px;
  }
  .muted {
    color: var(--muted, #6b7280);
  }
  .over {
    color: var(--primary, #0f7b45);
  }
  .under {
    color: var(--danger, #b33131);
  }
  .note {
    font-size: 0.85rem;
  }
</style>
