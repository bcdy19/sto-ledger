import { useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { lagLimit, useActions, useOverview, useRebuild, useRun, useRuns, useStartRun, type ReconItem, type ReconRunDetail } from '../api';
import { amount, dateTime, difference, fieldName, scopeNames, shortAddress, triggerNames } from '../format';

const scopeOrder = ['supply', 'institution', 'wallet', 'pledge', 'restriction', 'investor', 'agent'];

const value = (v: string) => (/^\d+$/.test(v) ? amount(v) : v);

export function ReconciliationPage() {
  const [selected, setSelected] = useState<number | 'latest'>('latest');
  const run = useRun(selected);
  const runs = useRuns();
  const actions = useActions();
  const overview = useOverview();
  const start = useStartRun();
  const sync = overview.data?.sync;
  const replaying = sync?.lag != null && sync.lag > lagLimit(overview.data?.token) + 3;

  return (
    <>
      <section className="panel recon-head">
        <div>
          <h2>온·오프체인 대사</h2>
          <p className="help">
            원장(Postgres)의 모든 잔량, 기관 합계, 투자자·에이전트 정보를 원장이 반영한 블록 시점의 컨트랙트 조회값과 비교합니다. 원장이
            새 블록을 반영하면 자동으로 실행됩니다.
          </p>
        </div>
        <button type="button" className="button primary" disabled={start.isPending} onClick={() => start.mutate(undefined, { onSuccess: () => setSelected('latest') })}>
          {start.isPending ? '대사 중…' : '지금 대사 실행'}
        </button>
      </section>
      {start.isError && <p className="message error">대사를 실행하지 못했습니다: {start.error.message}</p>}
      {replaying && <p className="notice">원장을 다시 만드는 중입니다. 블록 #{sync?.indexedBlock}까지 반영했고, 최신 블록은 #{sync?.headBlock}입니다.</p>}

      {run.isError && <p className="empty panel">아직 대사 기록이 없습니다. 원장이 블록을 반영하면 곧 첫 대사가 실행됩니다.</p>}
      {run.data && <RunResult run={run.data} isLatest={selected === 'latest' || run.data.id === runs.data?.[0]?.id} />}

      <div className="split even">
        <section className="panel">
          <div className="panel-head">
            <h2>대사 기록</h2>
            <p className="help">최근 30회</p>
          </div>
          <div className="table-wrap">
            <table className="plain runs">
              <thead>
                <tr>
                  <th scope="col">#</th>
                  <th scope="col">시각</th>
                  <th scope="col" className="num">블록</th>
                  <th scope="col">실행</th>
                  <th scope="col">결과</th>
                </tr>
              </thead>
              <tbody>
                {runs.data?.map((r) => {
                  const active = r.id === run.data?.id;
                  return (
                    <tr key={r.id} className={active ? 'active' : undefined} onClick={() => setSelected(r.id)}>
                      <td className="mono">
                        <button type="button" className="link-button" onClick={() => setSelected(r.id)} aria-pressed={active}>
                          #{r.id}
                        </button>
                      </td>
                      <td>{dateTime(r.finishedAt)}</td>
                      <td className="num mono">{r.block}</td>
                      <td>{triggerNames[r.trigger] ?? r.trigger}</td>
                      <td>
                        <RunTag mismatches={r.mismatches} error={r.error} />
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
        </section>

        <section className="panel">
          <div className="panel-head">
            <h2>조치 이력</h2>
          </div>
          {actions.data?.length === 0 && <p className="empty">아직 조치한 기록이 없습니다.</p>}
          <ol className="actions">
            {actions.data?.map((a) => (
              <li key={a.id}>
                <div>
                  <strong>{a.action === 'rebuild' ? '원장 재구축' : a.action}</strong>
                  {a.runId && (
                    <button type="button" className="link-button" onClick={() => setSelected(a.runId!)}>
                      근거 대사 #{a.runId}
                    </button>
                  )}
                </div>
                <p>{a.reason}</p>
                <span className="help">{dateTime(a.createdAt)}</span>
              </li>
            ))}
          </ol>
        </section>
      </div>
    </>
  );
}

function RunTag({ mismatches, error }: { mismatches: number; error: string | null }) {
  if (error) return <span className="tag tag-lock">중단</span>;
  if (mismatches > 0) return <span className="tag tag-debit">불일치 {mismatches}</span>;
  return <span className="tag tag-credit">일치</span>;
}

function RunResult({ run, isLatest }: { run: ReconRunDetail; isLatest: boolean }) {
  const ok = run.mismatches === 0 && !run.error;
  return (
    <>
      <section className={`panel run-status ${ok ? 'is-ok' : 'is-bad'}`}>
        <div className="run-verdict">
          <span className="run-icon" aria-hidden="true">
            {ok ? '✓' : '!'}
          </span>
          <div>
            <h2>
              {run.error ? '대사가 중간에 멈췄습니다' : ok ? '원장과 체인이 일치합니다' : `불일치 ${run.mismatches}건`}
            </h2>
            <p className="help">
              대사 #{run.id} · 블록 #{run.block} 기준 · {run.checks}개 항목 · {triggerNames[run.trigger] ?? run.trigger} 실행 ·{' '}
              {dateTime(run.finishedAt)}
              {!isLatest && ' · 이전 기록'}
            </p>
            {run.error && <p className="message error mono">{run.error}</p>}
          </div>
        </div>
      </section>

      {run.items.length > 0 && (
        <div className="split">
          <section className="panel">
            <div className="panel-head">
              <h2>불일치 항목</h2>
              <p className="help">차이 = 원장 − 체인</p>
            </div>
            <div className="table-wrap">
              <table className="plain mismatches">
                <thead>
                  <tr>
                    <th scope="col">구분</th>
                    <th scope="col">대상</th>
                    <th scope="col">항목</th>
                    <th scope="col" className="num">원장</th>
                    <th scope="col" className="num">체인</th>
                    <th scope="col" className="num">차이</th>
                  </tr>
                </thead>
                <tbody>
                  {[...run.items]
                    .sort((a, b) => scopeOrder.indexOf(a.scope) - scopeOrder.indexOf(b.scope))
                    .map((it, i) => (
                    <tr key={i}>
                      <td>{scopeNames[it.scope] ?? it.scope}</td>
                      <td>
                        <Subject item={it} />
                      </td>
                      <td>{fieldName(it.field, it.pledgeeLabel)}</td>
                      <td className="num mono">{value(it.ledgerValue)}</td>
                      <td className="num mono">{value(it.chainValue)}</td>
                      <td className="num mono diff">{difference(it.ledgerValue, it.chainValue) ?? '≠'}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </section>
          {isLatest && <RebuildPanel runId={run.id} />}
        </div>
      )}
    </>
  );
}

function Subject({ item }: { item: ReconItem }) {
  if (item.subject.startsWith('0x') && item.subject.length === 42) {
    return (
      <Link to={`/wallets/${item.subject}`} className="party">
        {item.subjectLabel ?? <span className="mono">{shortAddress(item.subject)}</span>}
      </Link>
    );
  }
  return <>{item.subject === 'token' ? '토큰' : item.subject}</>;
}

// The chain records what was executed, so the ledger is rebuilt from it rather than patched by hand.
function RebuildPanel({ runId }: { runId: number }) {
  const rebuild = useRebuild();
  const [reason, setReason] = useState('');

  function submit(event: FormEvent) {
    event.preventDefault();
    rebuild.mutate({ reason, runId }, { onSuccess: () => setReason('') });
  }

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>조치</h2>
      </div>
      <p className="help">
        체인에는 실제로 실행된 업무만 남아 있으므로, 원장 값을 손으로 고치지 않고 체인 이벤트로 원장을 처음부터 다시 만듭니다. 대사 기록과 조치
        이력은 그대로 남습니다.
      </p>
      <form className="rebuild-form" onSubmit={submit}>
        <label htmlFor="rebuild-reason">조치 사유</label>
        <textarea
          id="rebuild-reason"
          rows={3}
          required
          value={reason}
          placeholder={`예: 대사 #${runId} 불일치, 수동 수정 흔적`}
          onChange={(e) => setReason(e.target.value)}
        />
        <button type="submit" className="button danger" disabled={rebuild.isPending || reason.trim() === ''}>
          {rebuild.isPending ? '요청 중…' : '체인 기준으로 원장 재구축'}
        </button>
      </form>
      {rebuild.isSuccess && <p className="message">재구축을 시작했습니다. 인덱서가 다시 읽는 대로 자동 대사가 실행됩니다.</p>}
      {rebuild.isError && <p className="message error">재구축을 요청하지 못했습니다: {rebuild.error.message}</p>}
    </section>
  );
}
