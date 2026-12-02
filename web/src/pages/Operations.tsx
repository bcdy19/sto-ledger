import { useMemo, useRef, useState, type FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { useCreateRequest, useRegistry, useRequests, type RequestInput, type RequestKind } from '../api';
import { KindLabel, requestSummary, StatusSteps } from '../components/RequestBits';
import { ago, kindNames } from '../format';

type Field = 'counterparty' | 'amount' | 'reason' | 'institution';

// Which inputs each kind needs, and what the wallet means for it.
const forms: Partial<Record<RequestKind, { wallet: string; counterparty?: string; fields: Field[] }>> = {
  issue: { wallet: '받는 지갑', fields: ['amount'] },
  redeem: { wallet: '말소할 지갑', fields: ['amount'] },
  bookTransfer: { wallet: '보내는 지갑', counterparty: '받는 지갑', fields: ['counterparty', 'amount', 'institution'] },
  pledge: { wallet: '보유자', counterparty: '질권자', fields: ['counterparty', 'amount'] },
  releasePledge: { wallet: '보유자', counterparty: '질권자', fields: ['counterparty', 'amount'] },
  seize: { wallet: '보유자', fields: ['amount'] },
  releaseSeizure: { wallet: '보유자', fields: ['amount'] },
  restrict: { wallet: '보유자', fields: ['amount', 'reason'] },
  releaseRestriction: { wallet: '보유자', fields: ['amount', 'reason'] },
};

const filters = [
  { key: '', label: '전체' },
  { key: 'open', label: '진행 중' },
  { key: 'executed', label: '확정' },
  { key: 'rejected', label: '사전 거절' },
  { key: 'failed', label: '실행 실패' },
];

const newKey = () => crypto.randomUUID();

export function OperationsPage() {
  const [filter, setFilter] = useState('');
  const list = useRequests(filter);
  const counts = list.data?.counts ?? {};
  const open = (counts.requested ?? 0) + (counts.signed ?? 0) + (counts.sent ?? 0);

  return (
    <>
      <div className="split ops">
        <RequestForm />
        <section className="panel">
          <div className="panel-head">
            <h2>요청 흐름</h2>
          </div>
          <ol className="flow">
            <li>
              <strong>요청</strong>
              <span>멱등키와 함께 저장. 같은 키로 다시 보내면 같은 요청을 돌려줌</span>
            </li>
            <li>
              <strong>서명</strong>
              <span>현재 체인 상태로 사전 검증 → 논스 배정 → 서명한 트랜잭션을 DB에 먼저 저장</span>
            </li>
            <li>
              <strong>전송</strong>
              <span>저장한 바이트를 그대로 전송. 실패하거나 영수증이 늦으면 같은 해시로 재전송</span>
            </li>
            <li>
              <strong>확정</strong>
              <span>영수증 확인 후 결과 기록, 같은 트랜잭션에서 콜백 예약</span>
            </li>
          </ol>
          <p className="help">같은 지갑이 걸린 요청은 앞 요청이 확정된 뒤에 검증하고, 관계없는 요청은 한 블록에 함께 나갑니다.</p>
        </section>
      </div>

      <section className="panel">
        <div className="panel-head">
          <h2>업무 요청</h2>
          <div className="tabs" role="tablist" aria-label="상태 필터">
            {filters.map((f) => {
              const n = f.key === '' ? undefined : f.key === 'open' ? open : counts[f.key as keyof typeof counts];
              return (
                <button key={f.key} type="button" role="tab" aria-selected={filter === f.key} className="tab" onClick={() => setFilter(f.key)}>
                  {f.label}
                  {n ? <span className="tab-count">{n}</span> : null}
                </button>
              );
            })}
          </div>
        </div>
        <div className="table-wrap">
          <table className="plain requests">
            <thead>
              <tr>
                <th scope="col">지시번호</th>
                <th scope="col">업무</th>
                <th scope="col">내용</th>
                <th scope="col">진행</th>
                <th scope="col">결과</th>
                <th scope="col">요청 시각</th>
              </tr>
            </thead>
            <tbody>
              {list.data?.requests.map((r) => (
                <tr key={r.id}>
                  <td className="mono">
                    <Link to={`/operations/${r.id}`} className="party">
                      {r.instruction ?? `#${r.id}`}
                    </Link>
                  </td>
                  <td>
                    <KindLabel request={r} />
                  </td>
                  <td>{requestSummary(r)}</td>
                  <td>
                    <StatusSteps request={r} />
                  </td>
                  <td className="result">
                    {r.status === 'executed' && <span className="mono">블록 #{r.blockNumber}</span>}
                    {r.errorText && (
                      <span className="error-text" title={r.errorText}>
                        {r.errorText}
                      </span>
                    )}
                  </td>
                  <td>{ago(r.createdAt)}</td>
                </tr>
              ))}
            </tbody>
          </table>
        </div>
        {list.data?.requests.length === 0 && <p className="empty">요청이 없습니다.</p>}
      </section>
    </>
  );
}

function RequestForm() {
  const registry = useRegistry();
  const create = useCreateRequest();
  const navigate = useNavigate();
  const [kind, setKind] = useState<RequestKind>('issue');
  const [values, setValues] = useState({ wallet: '', counterparty: '', amount: '', reason: '100', institution: '', callbackUrl: '' });
  // One key per draft: kept across retries of the same draft, replaced once a request is accepted or the draft changes.
  const key = useRef(newKey());
  const form = forms[kind]!;

  const wallets = useMemo(() => {
    const seen = new Map<string, string>();
    registry.data?.investors.forEach((i) => seen.set(i.wallet, i.label ?? i.institution));
    registry.data?.known.forEach((k) => seen.set(k.address, k.label));
    return [...seen.entries()];
  }, [registry.data]);
  // Institutions with an agent first (they can sign book transfers), then any others investors belong to.
  const institutions = useMemo(
    () => [...new Set([...(registry.data?.agents.map((a) => a.institution) ?? []), ...(registry.data?.investors.map((i) => i.institution) ?? [])])],
    [registry.data],
  );

  function change(name: keyof typeof values, value: string) {
    key.current = newKey();
    setValues((v) => ({ ...v, [name]: value }));
  }

  function submit(event: FormEvent) {
    event.preventDefault();
    const input: RequestInput = { kind, wallet: values.wallet.trim() };
    if (form.fields.includes('counterparty')) input.counterparty = values.counterparty.trim();
    if (form.fields.includes('amount')) input.amount = values.amount.trim();
    if (form.fields.includes('reason')) input.reason = Number(values.reason);
    if (form.fields.includes('institution')) input.institution = values.institution || institutions[0];
    if (values.callbackUrl.trim()) input.callbackUrl = values.callbackUrl.trim();
    create.mutate(
      { key: key.current, input },
      {
        onSuccess: ({ request }) => {
          key.current = newKey();
          navigate(`/operations/${request.id}`);
        },
      },
    );
  }

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>새 업무 요청</h2>
      </div>
      <form className="request-form" onSubmit={submit}>
        <label>
          업무
          <select
            value={kind}
            onChange={(e) => {
              key.current = newKey();
              setKind(e.target.value as RequestKind);
            }}
          >
            {Object.keys(forms).map((k) => (
              <option key={k} value={k}>
                {kindNames[k]}
              </option>
            ))}
          </select>
        </label>
        <datalist id="wallets">
          {wallets.map(([address, label]) => (
            <option key={address} value={address} label={label} />
          ))}
        </datalist>
        <label>
          {form.wallet}
          <WalletInput value={values.wallet} wallets={wallets} onChange={(v) => change('wallet', v)} />
        </label>
        {form.fields.includes('counterparty') && (
          <label>
            {form.counterparty}
            <WalletInput value={values.counterparty} wallets={wallets} onChange={(v) => change('counterparty', v)} />
          </label>
        )}
        <div className="row">
          {form.fields.includes('amount') && (
            <label>
              수량(주)
              <input inputMode="numeric" required value={values.amount} onChange={(e) => change('amount', e.target.value)} />
            </label>
          )}
          {form.fields.includes('reason') && (
            <label>
              사유 코드
              <input type="number" min={0} max={65535} required value={values.reason} onChange={(e) => change('reason', e.target.value)} />
            </label>
          )}
          {form.fields.includes('institution') && (
            <label>
              처리 기관
              <select value={values.institution || institutions[0] || ''} onChange={(e) => change('institution', e.target.value)}>
                {institutions.map((i) => (
                  <option key={i}>{i}</option>
                ))}
              </select>
            </label>
          )}
        </div>
        <details>
          <summary>결과 콜백</summary>
          <label>
            콜백 URL
            <input
              type="url"
              placeholder="http://127.0.0.1:8090/api/dev/callbacks"
              value={values.callbackUrl}
              onChange={(e) => change('callbackUrl', e.target.value)}
            />
          </label>
          <p className="help">확정·실패·거절 시 HMAC 서명을 붙여 POST합니다. 로컬에서는 위 주소가 서명을 검증하는 테스트 수신기입니다.</p>
        </details>
        <button type="submit" className="button primary" disabled={create.isPending}>
          {create.isPending ? '보내는 중…' : '요청 보내기'}
        </button>
        {create.isError && (
          <p className="message error">
            {create.error.message}
            {create.error instanceof TypeError && ' · 다시 눌러도 같은 요청으로 처리됩니다.'}
          </p>
        )}
      </form>
    </section>
  );
}

function WalletInput({ value, wallets, onChange }: { value: string; wallets: [string, string][]; onChange: (v: string) => void }) {
  const label = wallets.find(([address]) => address.toLowerCase() === value.trim().toLowerCase())?.[1];
  return (
    <span className="wallet-input">
      <input list="wallets" required spellCheck={false} placeholder="0x… (목록에서 고르거나 입력)" value={value} onChange={(e) => onChange(e.target.value)} />
      {label && <span className="wallet-label">{label}</span>}
    </span>
  );
}
