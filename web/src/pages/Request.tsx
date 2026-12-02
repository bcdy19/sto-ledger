import { Link, useParams } from 'react-router-dom';
import { ApiError, useOverview, useRequest } from '../api';
import { KindLabel, requestSummary, StatusSteps } from '../components/RequestBits';
import { amount, dateTime, shortAddress, statusNames } from '../format';

export function RequestPage() {
  const id = Number(useParams().id);
  const request = useRequest(id);
  const explorer = useOverview().data?.token.explorer;

  if (request.isError) {
    const notFound = request.error instanceof ApiError && request.error.status === 404;
    return (
      <>
        <BackLink />
        <p className="message error">{notFound ? '없는 요청입니다.' : '요청을 불러오지 못했습니다.'}</p>
      </>
    );
  }
  const r = request.data;
  if (!r) return <BackLink />;
  const p = r.params;

  return (
    <>
      <BackLink />
      <section className="panel request-head">
        <div>
          <p className="help mono">{r.instruction ?? `요청 #${r.id}`}</p>
          <h2>
            <KindLabel request={r} /> · {requestSummary(r)}
          </h2>
        </div>
        <StatusSteps request={r} />
      </section>
      {r.errorText && (
        <p className={`notice ${r.status === 'failed' ? 'notice-bad' : ''}`}>
          {statusNames[r.status]}: <span className="mono">{r.errorText}</span>
        </p>
      )}

      <div className="split even">
        <section className="panel">
          <div className="panel-head">
            <h2>요청 내용</h2>
          </div>
          <dl className="facts">
            <Fact label="지갑" value={<Wallet address={p.wallet} label={r.walletLabel} />} />
            {p.counterparty && <Fact label={r.kind === 'bookTransfer' ? '받는 지갑' : '질권자'} value={<Wallet address={p.counterparty} label={r.counterpartyLabel} />} />}
            {p.amount && <Fact label="수량" value={`${amount(p.amount)}주`} />}
            {p.reason != null && <Fact label="사유 코드" value={p.reason} />}
            {p.institution && <Fact label="기관" value={p.institution} />}
            {p.investorRef && <Fact label="투자자 참조" value={p.investorRef} />}
            {p.callbackUrl && <Fact label="콜백" value={<span className="mono">{p.callbackUrl}</span>} />}
            <Fact label="요청 시각" value={dateTime(r.createdAt)} />
          </dl>
        </section>
        <section className="panel">
          <div className="panel-head">
            <h2>트랜잭션</h2>
          </div>
          {r.signer || r.txHash ? (
            <dl className="facts">
              {r.signer && <Fact label="서명 계정" value={<Wallet address={r.signer} label={r.signerLabel} />} />}
              {r.nonce != null && <Fact label="논스" value={<span className="mono">{r.nonce}</span>} />}
              {r.txHash && (
                <Fact
                  label="해시"
                  value={
                    explorer ? (
                      <a className="mono break party" href={`${explorer}/tx/${r.txHash}`} target="_blank" rel="noreferrer">
                        {r.txHash} ↗
                      </a>
                    ) : (
                      <span className="mono break">{r.txHash}</span>
                    )
                  }
                />
              )}
              {r.blockNumber != null && <Fact label="블록" value={<span className="mono">#{r.blockNumber}</span>} />}
              {r.gasUsed != null && <Fact label="가스" value={amount(String(r.gasUsed))} />}
            </dl>
          ) : (
            <p className="empty">{r.status === 'rejected' ? '사전 검증에서 거절되어 서명하지 않았습니다. 논스도 쓰지 않았습니다.' : '아직 서명 전입니다.'}</p>
          )}
        </section>
      </div>

      <div className="split even">
        <section className="panel">
          <div className="panel-head">
            <h2>상태 기록</h2>
          </div>
          <ol className="timeline">
            {r.timeline?.map((t, i) => (
              <li key={i} className={`tl-${t.status}`}>
                <strong>{statusNames[t.status]}</strong>
                <span className="help">{dateTime(t.at)}</span>
                {t.note && <span className="tl-note">{t.note}</span>}
              </li>
            ))}
          </ol>
        </section>
        <section className="panel">
          <div className="panel-head">
            <h2>콜백</h2>
          </div>
          {!r.callbacks?.length ? (
            <p className="empty">{p.callbackUrl ? '결과가 나오면 전송합니다.' : '콜백 URL 없이 보낸 요청입니다.'}</p>
          ) : (
            <ol className="timeline">
              {r.callbacks.map((c) => (
                <li key={c.id}>
                  <strong>{c.status === 'delivered' ? '전달됨' : c.status === 'failed' ? '전달 실패' : '재시도 대기'}</strong>
                  <span className="help">
                    시도 {c.attempts}회{c.deliveredAt && ` · ${dateTime(c.deliveredAt)}`}
                  </span>
                  {c.lastError && <span className="tl-note">{c.lastError}</span>}
                </li>
              ))}
            </ol>
          )}
        </section>
      </div>
    </>
  );
}

function Fact({ label, value }: { label: string; value: React.ReactNode }) {
  return (
    <>
      <dt>{label}</dt>
      <dd>{value}</dd>
    </>
  );
}

function Wallet({ address, label }: { address: string; label?: string }) {
  return (
    <Link to={`/wallets/${address}`} className="party">
      {label ?? <span className="mono">{shortAddress(address)}</span>}
    </Link>
  );
}

function BackLink() {
  return (
    <Link to="/operations" className="back-link">
      ← 업무 처리
    </Link>
  );
}
