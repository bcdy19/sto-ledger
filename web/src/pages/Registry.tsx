import { useMemo, useRef, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { useCreateRequest, useRegistry, useRequests } from '../api';
import { amount, sameAddress, shortAddress } from '../format';

const newKey = () => crypto.randomUUID();

export function RegistryPage() {
  const registry = useRegistry();
  const open = useRequests('open');
  const create = useCreateRequest();
  const [pending, setPending] = useState<string | null>(null);

  // A wallet with an open request shows it instead of the button, so a second click cannot queue a duplicate.
  const busy = (wallet: string) => open.data?.requests.find((r) => sameAddress(r.params.wallet, wallet));

  function toggle(wallet: string, verified: boolean) {
    setPending(wallet);
    create.mutate({ key: newKey(), input: { kind: 'setVerified', wallet, verified } }, { onSettled: () => setPending(null) });
  }

  return (
    <>
      <div className="split">
        <section className="panel">
          <div className="panel-head">
            <h2>투자자 등록부</h2>
            <p className="help">체인에는 개인정보 대신 기관 참조값의 해시만 기록됩니다.</p>
          </div>
          <div className="table-wrap">
            <table className="plain">
              <thead>
                <tr>
                  <th scope="col">투자자</th>
                  <th scope="col">기관</th>
                  <th scope="col">상태</th>
                  <th scope="col" className="num">보유</th>
                  <th scope="col" className="num">등록 블록</th>
                  <th scope="col">조치</th>
                </tr>
              </thead>
              <tbody>
                {registry.data?.investors.map((inv) => {
                  const request = busy(inv.wallet);
                  return (
                    <tr key={inv.wallet}>
                      <td>
                        <Link to={`/wallets/${inv.wallet}`} className="investor">
                          {inv.label ?? shortAddress(inv.wallet)}
                        </Link>
                        <span className="mono sub" title={`investorId ${inv.investorId}`}>
                          {shortAddress(inv.wallet)}
                        </span>
                      </td>
                      <td>{inv.institution}</td>
                      <td>
                        <span className={`tag ${inv.verified ? 'tag-credit' : 'tag-debit'}`}>{inv.verified ? '거래 가능' : '거래 정지'}</span>
                      </td>
                      <td className="num">{amount(inv.balance)}</td>
                      <td className="num mono">{inv.registeredBlock}</td>
                      <td>
                        {request ? (
                          <Link to={`/operations/${request.id}`} className="party">
                            처리 중…
                          </Link>
                        ) : (
                          <button
                            type="button"
                            className="button compact secondary"
                            disabled={pending === inv.wallet}
                            onClick={() => toggle(inv.wallet, !inv.verified)}
                          >
                            {inv.verified ? '거래 정지' : '거래 복구'}
                          </button>
                        )}
                      </td>
                    </tr>
                  );
                })}
              </tbody>
            </table>
          </div>
          {create.isError && <p className="message error">{create.error.message}</p>}
        </section>
        <RegisterForm
          institutions={[...new Set([...(registry.data?.agents.map((a) => a.institution) ?? []), ...(registry.data?.investors.map((i) => i.institution) ?? []), 'INST-A', 'INST-B'])]}
        />
      </div>

      <section className="panel">
        <div className="panel-head">
          <h2>계좌관리기관 에이전트</h2>
          <p className="help">에이전트는 자기 기관 소속 지갑의 계좌대체만 할 수 있습니다.</p>
        </div>
        <table className="plain">
          <thead>
            <tr>
              <th scope="col">기관</th>
              <th scope="col">에이전트</th>
            </tr>
          </thead>
          <tbody>
            {registry.data?.agents.map((a) => (
              <tr key={a.agent}>
                <td>{a.institution}</td>
                <td>
                  {a.label ?? ''} <span className="mono sub-inline">{a.agent}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </section>
    </>
  );
}

function RegisterForm({ institutions }: { institutions: string[] }) {
  const create = useCreateRequest();
  const key = useRef(newKey());
  const [wallet, setWallet] = useState('');
  const [ref, setRef] = useState('');
  const [institution, setInstitution] = useState('');
  const [done, setDone] = useState<number | null>(null);
  const chosen = institution || institutions[0] || '';
  const valid = useMemo(() => /^0x[0-9a-fA-F]{40}$/.test(wallet.trim()), [wallet]);

  function submit(event: FormEvent) {
    event.preventDefault();
    create.mutate(
      { key: key.current, input: { kind: 'registerInvestor', wallet: wallet.trim(), investorRef: ref.trim(), institution: chosen } },
      {
        onSuccess: ({ request }) => {
          key.current = newKey();
          setDone(request.id);
          setWallet('');
          setRef('');
        },
      },
    );
  }

  return (
    <section className="panel">
      <div className="panel-head">
        <h2>투자자 등록</h2>
      </div>
      <form className="request-form" onSubmit={submit}>
        <label>
          지갑 주소
          <input
            required
            spellCheck={false}
            placeholder="0x…"
            value={wallet}
            onChange={(e) => {
              key.current = newKey();
              setWallet(e.target.value);
            }}
          />
        </label>
        <label>
          기관 내부 참조값
          <input
            required
            placeholder="예: INST-A/고객번호 1024"
            value={ref}
            onChange={(e) => {
              key.current = newKey();
              setRef(e.target.value);
            }}
          />
        </label>
        <label>
          소속 기관
          <select value={chosen} onChange={(e) => setInstitution(e.target.value)}>
            {institutions.map((i) => (
              <option key={i}>{i}</option>
            ))}
          </select>
        </label>
        <p className="help">참조값은 keccak256 해시로만 체인에 올라갑니다. 지갑은 처음 등록한 기관에 묶입니다.</p>
        <button type="submit" className="button primary" disabled={create.isPending || !valid}>
          등록 요청
        </button>
        {done && (
          <p className="message">
            요청을 보냈습니다. <Link to={`/operations/${done}`}>진행 상황 보기</Link>
          </p>
        )}
        {create.isError && <p className="message error">{create.error.message}</p>}
      </form>
    </section>
  );
}
